package httpapi

import (
	"errors"
	"log"

	"example.com/practice-11-architecture/internal/task"
	"github.com/gin-gonic/gin"
)

type handler struct{ service *task.Service }

func New(service *task.Service) *gin.Engine {
	h := handler{service: service}
	r := baseRouter()
	v := r.Group("/api/v1")
	v.GET("/projects", h.projects)
	v.GET("/tasks", h.list)
	v.GET("/tasks/:id", h.get)
	v.POST("/tasks", h.create)
	v.PUT("/tasks/:id", h.update)
	v.DELETE("/tasks/:id", h.delete)
	return r
}

func report(c *gin.Context, err error) {
	switch {
	case errors.Is(err, task.ErrInvalid):
		fail(c, 400, err.Error())
	case errors.Is(err, task.ErrNotFound):
		fail(c, 404, "record not found")
	case errors.Is(err, task.ErrConflict):
		fail(c, 409, "related record unavailable")
	default:
		log.Print("task operation failed")
		fail(c, 500, "internal server error")
	}
}

func (h handler) projects(c *gin.Context) {
	rows, err := h.service.Projects(c.Request.Context())
	if err != nil {
		report(c, err)
		return
	}
	c.JSON(200, rows)
}
func (h handler) list(c *gin.Context) {
	f := task.Filter{Status: c.Query("status")}
	if value, exists := c.GetQuery("project_id"); exists {
		id, ok := positiveID(value)
		if !ok {
			fail(c, 400, "invalid project_id")
			return
		}
		f.ProjectID = id
	}
	rows, err := h.service.List(c.Request.Context(), f)
	if err != nil {
		report(c, err)
		return
	}
	c.JSON(200, rows)
}
func (h handler) get(c *gin.Context) {
	// TODO: parse ID, call the service, and map the result to HTTP.
	id, ok := positiveID(c.Param("id"))
	if !ok {
		fail(c, 400, "invalid id")
		return
	}

	t, err := h.service.Get(c.Request.Context(), id)
	if err != nil {
		report(c, err)
		return
	}

	c.JSON(200, t)
}
func (h handler) create(c *gin.Context) {
	var req createRequest
	if !readJSON(c, &req) {
		return
	}
	row, err := h.service.Create(c.Request.Context(), task.Task{ProjectID: req.ProjectID, Title: req.Title, Priority: req.Priority})
	if err != nil {
		report(c, err)
		return
	}
	c.JSON(201, row)
}
func (h handler) update(c *gin.Context) {
	id, ok := positiveID(c.Param("id"))
	if !ok {
		fail(c, 400, "invalid id")
		return
	}
	var req updateRequest
	if !readJSON(c, &req) {
		return
	}
	row, err := h.service.Update(c.Request.Context(), task.Task{ID: id, Title: req.Title, Status: req.Status, Priority: req.Priority})
	if err != nil {
		report(c, err)
		return
	}
	c.JSON(200, row)
}
func (h handler) delete(c *gin.Context) {
	id, ok := positiveID(c.Param("id"))
	if !ok {
		fail(c, 400, "invalid id")
		return
	}
	if err := h.service.Delete(c.Request.Context(), id); err != nil {
		report(c, err)
		return
	}
	c.Status(204)
}
