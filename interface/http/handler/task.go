package handler

import (
	"encoding/json/v2"
	"net/http"
	"time"

	"github.com/kanaru-ssk/go-http-server/domain/task"
	"github.com/kanaru-ssk/go-http-server/interface/http/response"
	"github.com/kanaru-ssk/go-http-server/usecase"
)

type TaskHandler struct {
	taskUseCase *usecase.TaskUseCase
}

func NewTaskHandler(
	taskUseCase *usecase.TaskUseCase,
) *TaskHandler {
	return &TaskHandler{
		taskUseCase: taskUseCase,
	}
}

// POST /core/v1/task/get
func (h *TaskHandler) HandleGetV1(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request struct {
		ID string `json:"id"`
	}

	// 400, 413
	if err := json.UnmarshalRead(r.Body, &request); err != nil {
		response.RenderDecodeError(ctx, w, "handler.TaskHandler.HandleGetV1", err)
		return
	}

	t, err := h.taskUseCase.Get(ctx, request.ID)
	if err != nil {
		response.RenderError(ctx, w, "handler.TaskHandler.HandleGetV1", err, []response.ErrResMap{
			// 400
			{Err: task.ErrInvalidID, StatusCode: http.StatusBadRequest, ErrorCode: response.ErrTaskInvalidID},
			// 404
			{Err: task.ErrNotFound, StatusCode: http.StatusNotFound, ErrorCode: response.ErrNotFound},
			// 500: 上記以外
		})
		return
	}

	// 200
	response.RenderJson(ctx, w, http.StatusOK, response.MapTask(t))
}

// POST /core/v1/task/list
func (h *TaskHandler) HandleListV1(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	t, err := h.taskUseCase.List(ctx)
	if err != nil {
		// 500
		response.RenderError(ctx, w, "handler.TaskHandler.HandleListV1", err, nil)
		return
	}

	// 200
	response.RenderJson(ctx, w, http.StatusOK, response.MapTaskList(t))
}

// POST /core/v1/task/create
func (h *TaskHandler) HandleCreateV1(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request struct {
		Title string `json:"title"`
	}

	// 400, 413
	if err := json.UnmarshalRead(r.Body, &request); err != nil {
		response.RenderDecodeError(ctx, w, "handler.TaskHandler.HandleCreateV1", err)
		return
	}

	t, err := h.taskUseCase.Create(ctx, request.Title)
	if err != nil {
		response.RenderError(ctx, w, "handler.TaskHandler.HandleCreateV1", err, []response.ErrResMap{
			// 400
			{Err: task.ErrInvalidTitle, StatusCode: http.StatusBadRequest, ErrorCode: response.ErrTaskInvalidTitle},
			// 500: 上記以外
		})
		return
	}

	// 200
	response.RenderJson(ctx, w, http.StatusOK, response.MapTask(t))
}

// POST /core/v1/task/update
func (h *TaskHandler) HandleUpdateV1(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request struct {
		ID     string `json:"id"`
		Title  string `json:"title"`
		Status string `json:"status"`
	}

	// 400, 413
	if err := json.UnmarshalRead(r.Body, &request); err != nil {
		response.RenderDecodeError(ctx, w, "handler.TaskHandler.HandleUpdateV1", err)
		return
	}

	t, err := h.taskUseCase.Update(ctx, request.ID, request.Title, request.Status)
	if err != nil {
		response.RenderError(ctx, w, "handler.TaskHandler.HandleUpdateV1", err, []response.ErrResMap{
			// 400
			{Err: task.ErrInvalidID, StatusCode: http.StatusBadRequest, ErrorCode: response.ErrTaskInvalidID},
			{Err: task.ErrInvalidTitle, StatusCode: http.StatusBadRequest, ErrorCode: response.ErrTaskInvalidTitle},
			{Err: task.ErrInvalidStatus, StatusCode: http.StatusBadRequest, ErrorCode: response.ErrTaskInvalidStatus},
			// 404
			{Err: task.ErrNotFound, StatusCode: http.StatusNotFound, ErrorCode: response.ErrNotFound},
			// 500: 上記以外
		})
		return
	}

	// 200
	response.RenderJson(ctx, w, http.StatusOK, response.MapTask(t))
}

// POST /core/v1/task/delete
func (h *TaskHandler) HandleDeleteV1(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request struct {
		ID string `json:"id"`
	}

	// 400, 413
	if err := json.UnmarshalRead(r.Body, &request); err != nil {
		response.RenderDecodeError(ctx, w, "handler.TaskHandler.HandleDeleteV1", err)
		return
	}

	if err := h.taskUseCase.Delete(ctx, request.ID); err != nil {
		response.RenderError(ctx, w, "handler.TaskHandler.HandleDeleteV1", err, []response.ErrResMap{
			// 400
			{Err: task.ErrInvalidID, StatusCode: http.StatusBadRequest, ErrorCode: response.ErrTaskInvalidID},
			// 404
			{Err: task.ErrNotFound, StatusCode: http.StatusNotFound, ErrorCode: response.ErrNotFound},
			// 500: 上記以外
		})
		return
	}

	// 204
	w.WriteHeader(http.StatusNoContent)
}

// POST /core/v1/task/done
func (h *TaskHandler) HandleDoneV1(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var request struct {
		ID string `json:"id"`
	}

	// 400, 413
	if err := json.UnmarshalRead(r.Body, &request); err != nil {
		response.RenderDecodeError(ctx, w, "handler.TaskHandler.HandleDoneV1", err)
		return
	}

	// 他のチームの作業に影響しないように、開発中はmockデータを返しておく
	// 200
	response.RenderJson(ctx, w, http.StatusOK, response.Task{
		ID:        "id",
		Title:     "title",
		Status:    "TODO",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	})

	// 400

	// 404

	// 500
}
