package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"micro-blog/views"
	"net/http"
	"strconv"

	watermillhttp "github.com/ThreeDotsLabs/watermill-http/v2/pkg/http"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/a-h/templ"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

// DatastarFragment wraps a templ component with a selector for Datastar
type DatastarFragment struct {
	Selector  string
	Component templ.Component
}

// DatastarSSEMarshaler formats SSE events for Datastar
type DatastarSSEMarshaler struct{}

func (m DatastarSSEMarshaler) Marshal(ctx context.Context, payload interface{}) (watermillhttp.ServerSentEvent, error) {
	fragment, ok := payload.(DatastarFragment)
	if !ok {
		// Fallback for string payloads (backward compatibility)
		if str, ok := payload.(string); ok {
			return watermillhttp.ServerSentEvent{
				Event: "datastar-patch-elements",
				Data:  []byte(fmt.Sprintf("elements <div id=\"post-stats-unknown\">%s</div>", str)),
			}, nil
		}
		return watermillhttp.ServerSentEvent{}, fmt.Errorf("expected DatastarFragment, got %T", payload)
	}

	// Render the templ component to HTML
	var buf bytes.Buffer
	if err := fragment.Component.Render(ctx, &buf); err != nil {
		return watermillhttp.ServerSentEvent{}, err
	}

	// Format as Datastar SSE event
	html := buf.String()
	// Extract ID from selector (remove # if present)
	selectorID := fragment.Selector
	if len(selectorID) > 0 && selectorID[0] == '#' {
		selectorID = selectorID[1:]
	}
	// Format as: elements <div id="selector">html</div>
	data := fmt.Sprintf("elements <div id=\"%s\">%s</div>", selectorID, html)

	return watermillhttp.ServerSentEvent{
		Event: "datastar-patch-elements",
		Data:  []byte(data),
	}, nil
}

type Handler struct {
	repo     *Repository
	eventBus *cqrs.EventBus
}

func NewHandler(repo *Repository, eventBus *cqrs.EventBus, sseRouter watermillhttp.SSERouter) *echo.Echo {
	h := Handler{
		repo:     repo,
		eventBus: eventBus,
	}

	marshaler := cqrs.JSONMarshaler{}
	topic := marshaler.Name(PostStatsUpdated{})
	statsHandler := sseRouter.AddHandler(topic, &statsStream{repo: repo})

	e := echo.New()
	e.Use(middleware.Recover())
	e.Use(middleware.Logger())

	e.GET("/", h.AllPosts)
	e.POST("/posts/:id/reactions/:reaction_id", h.AddReaction)
	e.GET("/posts/:id/stats", func(c echo.Context) error {
		postID := c.Param("id")
		c.Request().SetPathValue("id", postID)

		statsHandler(c.Response(), c.Request())
		return nil
	})
	return e
}

func (h Handler) AllPosts(c echo.Context) error {
	posts, err := h.repo.AllPosts(c.Request().Context())
	if err != nil {
		return err
	}

	for _, post := range posts {
		event := PostViewed{
			PostID: post.ID,
		}

		err = h.eventBus.Publish(c.Request().Context(), event)
		if err != nil {
			return err
		}
	}

	var postViews []views.Post
	for _, post := range posts {
		postViews = append(postViews, newPostView(post))
	}

	return views.Index(postViews).Render(c.Request().Context(), c.Response())
}

func (h Handler) AddReaction(c echo.Context) error {
	postID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return err
	}

	reactionID := c.Param("reaction_id")

	var found bool
	for _, r := range allReactions {
		if r.ID == reactionID {
			found = true
			break
		}
	}

	if !found {
		return c.String(http.StatusBadRequest, "invalid reaction ID")
	}

	event := PostReactionAdded{
		PostID:     postID,
		ReactionID: reactionID,
	}

	err = h.eventBus.Publish(c.Request().Context(), event)
	if err != nil {
		return err
	}

	reaction := mustReactionByID(reactionID)

	return views.UpdatedButton(reaction.Label).Render(c.Request().Context(), c.Response())
}

type statsStream struct {
	repo *Repository
}

func (s *statsStream) InitialStreamResponse(w http.ResponseWriter, r *http.Request) (response any, ok bool) {
	postIDStr := r.PathValue("id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("invalid post ID"))
		return nil, false
	}

	stats, err := s.getStats(r.Context(), postID, nil)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(err.Error()))
		return nil, false
	}

	// Return DatastarFragment instead of HTML string
	return DatastarFragment{
		Selector:  fmt.Sprintf("#post-stats-%d", postID),
		Component: views.PostStatsView(stats),
	}, true
}

func (s *statsStream) NextStreamResponse(r *http.Request, msg *message.Message) (response any, ok bool) {
	postIDStr := r.PathValue("id")
	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		fmt.Println("invalid post ID")
		return nil, false
	}

	var event PostStatsUpdated
	err = json.Unmarshal(msg.Payload, &event)
	if err != nil {
		fmt.Println("cannot unmarshal: " + err.Error())
		return nil, false
	}

	if event.PostID != postID {
		return nil, false
	}

	stats, err := s.getStats(r.Context(), postID, &event)
	if err != nil {
		fmt.Println("could not get stats: " + err.Error())
		return nil, false
	}

	// Return DatastarFragment instead of HTML string
	return DatastarFragment{
		Selector:  fmt.Sprintf("#post-stats-%d", postID),
		Component: views.PostStatsView(stats),
	}, true
}

func (s *statsStream) getStats(ctx context.Context, postID int, event *PostStatsUpdated) (views.PostStats, error) {
	post, err := s.repo.PostByID(ctx, postID)
	if err != nil {
		return views.PostStats{}, err
	}

	var reactions []views.Reaction

	for _, r := range allReactions {
		reactions = append(reactions, views.Reaction{
			ID:          r.ID,
			Label:       r.Label,
			Count:       fmt.Sprint(post.Reactions[r.ID]),
			JustChanged: event != nil && event.ReactionUpdated != nil && *event.ReactionUpdated == r.ID,
		})
	}

	return views.PostStats{
		PostID: fmt.Sprint(post.ID),
		Views: views.PostViews{
			Count:       fmt.Sprint(post.Views),
			JustChanged: event != nil && event.ViewsUpdated,
		},
		Reactions: reactions,
	}, nil
}

func newPostView(p Post) views.Post {
	return views.Post{
		ID:      fmt.Sprint(p.ID),
		Content: p.Content,
		Author:  p.Author,
		Date:    p.CreatedAt.Format("02 Jan 2006 15:04"),
	}
}
