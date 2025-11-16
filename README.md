# Server-Sent Events with Watermill and Datastar

This example demonstrates how to implement real-time updates in a web application using Server-Sent Events (SSE) with [Watermill](https://watermill.io/) and [Datastar](https://datastar-ui.com/). 

This project is adapted from the original [Watermill SSE example](https://github.com/ThreeDotsLabs/watermill/blob/57df62163289e02aef999279f80301f8756a8d57/_examples/real-world-examples/server-sent-events) that used htmx, replacing htmx with Datastar for frontend reactivity.

## Overview

The application showcases a real-time micro-blog where users can:
- View posts with live view counts
- React to posts with emoji reactions
- See real-time updates pushed to all connected clients via SSE

The backend uses Watermill for event-driven architecture with Google Cloud Pub/Sub (or emulator), and the frontend leverages Datastar to handle dynamic content updates efficiently.

## Key Differences from Original Example

- **Frontend Framework**: Replaced htmx with Datastar
- **SSE Format**: Custom Datastar SSE marshaler that formats events as `event: datastar-patch-elements` with `data: elements <div>...</div>` format

## Prerequisites

- Go 1.24 or later
- Docker and Docker Compose
- Google Cloud Pub/Sub (or use the emulator included in docker-compose)

## Setup

1. **Clone the repository** (if applicable) or navigate to the project directory

2. **Start the application with Docker Compose:**

   ```bash
   docker-compose up --build
   ```

   This will start:
   - The Go application server (port 8080)
   - PostgreSQL database (port 5432)
   - Google Cloud Pub/Sub emulator (port 8681)

3. **Access the application:**

   Open your browser and navigate to `http://localhost:8080`

## Architecture

### Backend Components

- **Event Bus**: Uses Watermill's CQRS EventBus to publish events (PostViewed, PostReactionAdded)
- **Event Processor**: Processes events and publishes PostStatsUpdated events
- **SSE Router**: Manages client connections and streams PostStatsUpdated events to connected clients
- **Repository**: Handles database operations for posts and reactions
- **HTTP Handlers**: Serve the main page and handle user interactions

### Frontend Components

- **Datastar Integration**: Loaded via CDN, handles reactive DOM updates
- **Templ Templates**: Type-safe HTML templates with Datastar directives
- **SSE Connection**: Automatically established via `data-init="@get('/posts/:id/stats')"` directive

### Event Flow

1. User views a post → `PostViewed` event published
2. User reacts to a post → `PostReactionAdded` event published
3. Event processor updates database and publishes `PostStatsUpdated`
4. SSE router streams `PostStatsUpdated` to all connected clients
5. Datastar receives SSE event and updates the DOM

## Project Structure

```
.
├── main.go              # Application entry point
├── events.go            # Event definitions and router setup
├── http.go              # HTTP handlers and SSE router
├── models.go            # Data models
├── repository.go        # Database operations
├── views/               # Templ templates
│   ├── base.templ      # Base HTML template
│   └── pages.templ     # Page components
└── docker-compose.yml   # Docker services configuration
```

## Key Files

- **`main.go`**: Initializes database, routers, and starts the HTTP server
- **`events.go`**: Defines event types and sets up Watermill routers (EventsRouter, SSERouter)
- **`http.go`**: Contains HTTP handlers, SSE handler, and DatastarSSEMarshaler
- **`views/pages.templ`**: HTML templates with Datastar directives

## Environment Variables

The application requires the following environment variables:

- `PORT`: Server port (default: 8080)
- `DATABASE_URL`: PostgreSQL connection string
- `PUBSUB_PROJECT_ID`: Google Cloud Pub/Sub project ID (use "local" for emulator)
- `PUBSUB_EMULATOR_HOST`: Pub/Sub emulator host (for local development)

These are configured in `docker-compose.yml` for local development.

## Development

The Docker setup includes hot-reloading via `reflex`. When you modify Go files, the server will automatically rebuild and restart.

To run without Docker:

```bash
go run .
```

Make sure to set the required environment variables and have PostgreSQL and Pub/Sub running.

## How It Works

### SSE Event Format

The custom `DatastarSSEMarshaler` formats SSE events for Datastar:

```
event: datastar-patch-elements

data: elements <div id="post-stats-1">...</div>
```

This format allows Datastar to patch the DOM efficiently.

### Datastar Directives

- `data-init="@get('/posts/:id/stats')"`: Establishes SSE connection on element load
- `data-on:click="@post('/posts/:id/reactions/:reaction_id')"`: Handles reaction button clicks

## References

- [Watermill Documentation](https://watermill.io/docs/getting-started/)
- [Watermill SSE Example (Original)](https://github.com/ThreeDotsLabs/watermill/blob/57df62163289e02aef999279f80301f8756a8d57/_examples/real-world-examples/server-sent-events)
- [Datastar Documentation](https://datastar-ui.com/docs)
- [templ Documentation](https://templ.guide/)

## License

This project is licensed under the MIT License.

---

*Note: This example is adapted from the original Watermill SSE example, replacing htmx with Datastar for frontend reactivity.*

