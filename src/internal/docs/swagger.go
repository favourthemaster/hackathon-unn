package docs

import "github.com/gofiber/fiber/v2"

// OpenAPISpec holds the OpenAPI 3.0 specification for the Task Management API.
// Kept inline for simplicity (no external generation step needed).
const OpenAPISpec = `{
  "openapi": "3.0.3",
  "info": {
    "title": "Task Management API",
    "version": "1.0.0",
    "description": "Session-based auth with Redis in-memory storage for users & tasks"
  },
  "paths": {
    "/auth/register": {
      "post": {
        "summary": "Register user",
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/RegisterRequest"}}}},
        "responses": {"200": {"description": "Registered", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/StandardResponse"}}}}}
      }
    },
    "/auth/login": {
      "post": {
        "summary": "Login user",
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/LoginRequest"}}}},
        "responses": {"200": {"description": "Logged in", "headers": {"Set-Cookie": {"schema": {"type": "string"}}}, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/StandardResponse"}}}}}
      }
    },
    "/auth/logout": {
      "post": {
        "summary": "Logout user",
        "responses": {"200": {"description": "Logged out", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/StandardResponse"}}}}},
        "security": [{"sessionCookie": []}]
      }
    },
    "/tasks": {
      "get": {
        "summary": "List tasks",
        "responses": {"200": {"description": "Task list", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/StandardResponse"}}}}},
        "security": [{"sessionCookie": []}]
      },
      "post": {
        "summary": "Create task",
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/CreateTaskRequest"}}}},
        "responses": {"201": {"description": "Created", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/StandardResponse"}}}}},
        "security": [{"sessionCookie": []}]
      }
    },
    "/tasks/{id}": {
      "get": {
        "summary": "Get task",
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "string", "format": "uuid"}}],
        "responses": {"200": {"description": "Task", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/StandardResponse"}}}}, "404": {"description": "Not found"}},
        "security": [{"sessionCookie": []}]
      },
      "put": {
        "summary": "Update task",
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "string", "format": "uuid"}}],
        "requestBody": {"required": true, "content": {"application/json": {"schema": {"$ref": "#/components/schemas/UpdateTaskRequest"}}}},
        "responses": {"200": {"description": "Updated", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/StandardResponse"}}}}},
        "security": [{"sessionCookie": []}]
      },
      "delete": {
        "summary": "Delete task",
        "parameters": [{"name": "id", "in": "path", "required": true, "schema": {"type": "string", "format": "uuid"}}],
        "responses": {"200": {"description": "Deleted", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/StandardResponse"}}}}},
        "security": [{"sessionCookie": []}]
      }
    }
  },
  "components": {
    "securitySchemes": {
      "sessionCookie": {"type": "apiKey", "in": "cookie", "name": "fiber_session"}
    },
    "schemas": {
      "RegisterRequest": {"type": "object", "required": ["email", "password"], "properties": {"email": {"type": "string", "format": "email"}, "password": {"type": "string", "minLength": 8}}},
      "LoginRequest": {"type": "object", "required": ["email", "password"], "properties": {"email": {"type": "string", "format": "email"}, "password": {"type": "string"}}},
      "CreateTaskRequest": {"type": "object", "required": ["title"], "properties": {"title": {"type": "string"}}},
      "UpdateTaskRequest": {"type": "object", "properties": {"title": {"type": "string"}, "status": {"type": "string", "enum": ["pending", "done"]}}},
      "TaskResponse": {"type": "object", "properties": {"id": {"type": "string", "format": "uuid"}, "owner_id": {"type": "string", "format": "uuid"}, "title": {"type": "string"}, "status": {"type": "string"}}},
      "UserResponse": {"type": "object", "properties": {"id": {"type": "string", "format": "uuid"}, "email": {"type": "string", "format": "email"}}},
      "StandardResponse": {"type": "object", "properties": {"success": {"type": "boolean"}, "data": {}, "message": {"type": "string"}, "error": {"type": "string"}, "timestamp": {"type": "string", "format": "date-time"}}}
    }
  }
}`

// Register mounts the swagger JSON and a lightweight UI page.
func Register(app *fiber.App) {
	app.Get("/swagger/openapi.json", func(c *fiber.Ctx) error {
		c.Type("json")
		return c.SendString(OpenAPISpec)
	})
	// Simple HTML page loading Swagger UI from CDN
	app.Get("/swagger", func(c *fiber.Ctx) error {
		return c.Type("html").SendString(`<!doctype html><html><head><title>Swagger UI</title><link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css"/></head><body><div id="swagger-ui"></div><script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script><script>window.onload=()=>{SwaggerUIBundle({url:'/swagger/openapi.json',dom_id:'#swagger-ui'});};</script></body></html>`)
	})
}
