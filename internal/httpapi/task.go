package httpapi

import (
	"net/http"
	"time"
	"uuid"

	"github.com/kanaru-ssk/go-http-server/internal/model/task"
)

// taskResponse は API が返すタスクの表現。
// モデルの型と分けることで、内部の変更が API に漏れないようにする。
type taskResponse struct {
	ID        uuid.UUID   `json:"id"`
	Title     string      `json:"title"`
	Status    task.Status `json:"status"`
	CreatedAt time.Time   `json:"createdAt"`
	UpdatedAt time.Time   `json:"updatedAt"`
}

func newTaskResponse(t task.Task) taskResponse {
	return taskResponse{
		ID:        t.ID,
		Title:     t.Title,
		Status:    t.Status,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
}

// GET /tasks
func (a *api) listTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := a.tasks.List(r.Context())
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	res := struct {
		Tasks []taskResponse `json:"tasks"`
	}{
		Tasks: make([]taskResponse, 0, len(tasks)),
	}
	for _, t := range tasks {
		res.Tasks = append(res.Tasks, newTaskResponse(t))
	}
	a.writeJSON(w, r, http.StatusOK, res)
}

// POST /tasks
func (a *api) createTask(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		a.writeError(w, r, err)
		return
	}

	t, err := a.tasks.Create(r.Context(), req.Title)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	w.Header().Set("Location", "/tasks/"+t.ID.String())
	a.writeJSON(w, r, http.StatusCreated, newTaskResponse(t))
}

// GET /tasks/{id}
func (a *api) getTask(w http.ResponseWriter, r *http.Request) {
	id, err := taskID(r)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	t, err := a.tasks.Get(r.Context(), id)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	a.writeJSON(w, r, http.StatusOK, newTaskResponse(t))
}

// PATCH /tasks/{id}
func (a *api) updateTask(w http.ResponseWriter, r *http.Request) {
	id, err := taskID(r)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	// 省略されたフィールドは変更しないため、ポインタで受け取る。
	var req struct {
		Title  *string      `json:"title"`
		Status *task.Status `json:"status"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		a.writeError(w, r, err)
		return
	}

	t, err := a.tasks.Update(r.Context(), id, task.Patch{Title: req.Title, Status: req.Status})
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	a.writeJSON(w, r, http.StatusOK, newTaskResponse(t))
}

// DELETE /tasks/{id}
func (a *api) deleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := taskID(r)
	if err != nil {
		a.writeError(w, r, err)
		return
	}

	if err := a.tasks.Delete(r.Context(), id); err != nil {
		a.writeError(w, r, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// taskID はパスの {id} をタスクの ID として解釈する。
// UUID として不正な値を指すタスクは存在しないため、ErrNotFound として扱う。
func taskID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return uuid.UUID{}, task.ErrNotFound
	}
	return id, nil
}
