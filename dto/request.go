package dto

type CreateTodoRequest struct {
	Title        string `json:"title" validate:"required,min=3"`
    Description  string `json:"description"`
    ScheduleTime string `json:"schedule_time" validate:"required"`
    ScheduleDate *string `json:"schedule_date"` //nullable
    IsRecurring  bool   `json:"is_recurring"`
}

type UpdateTodoRequest struct {
	Title        *string `json:"title" validate:"omitempty,min=3"`
    Description  *string `json:"description"`
    ScheduleTime *string `json:"schedule_time"`
    ScheduleDate *string `json:"schedule_date"`
    IsRecurring  *bool   `json:"is_recurring"`
    IsCompleted  *bool   `json:"is_completed"`
}