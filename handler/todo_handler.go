package handler

import (
	"application/dto"
	"application/service"
	"application/utils"

	"github.com/gofiber/fiber/v2"
)

type TodoHandler struct {
	service *service.TodoService
}

func NewTodoHandler(service *service.TodoService) *TodoHandler {
	return &TodoHandler{service: service}
}

func (h *TodoHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateTodoRequest

	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, 400, err.Error())
	}

	   if errs := utils.ValidateStruct(req); len(errs) > 0 {
        return c.Status(400).JSON(fiber.Map{
            "success": false,
            "errors":  errs,
        })
    }


	todo, err := h.service.Create(&req)
	if err != nil {
		return utils.Error(c, 400, err.Error())
	}

	return utils.Success(c, "todo berhasil dibuat", todo)
}

func (h *TodoHandler) FindAll(c *fiber.Ctx) error {
	todo, err := h.service.FindAll()
	if err != nil {
		return utils.Error(c, 400, err.Error())
	}
	return utils.Success(c, "request berhasil", todo)

}

func (h *TodoHandler) FindById(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return utils.Error(c, 400, err.Error())
	}

	todo, err := h.service.FindById(uint(id))
	if err != nil {
		return utils.Error(c, 400, err.Error())
	}
	return utils.Success(c, "request berhasil", todo)
}

func (h *TodoHandler) Update(c *fiber.Ctx) error {
	var req dto.UpdateTodoRequest
	if err := c.BodyParser(&req); err != nil {
		return utils.Error(c, 400, err.Error())
	}
	id, err := c.ParamsInt("id")
	if err != nil {
		return utils.Error(c, 400, err.Error())
	}

	todo, err := h.service.Update(uint(id), &req)
	if err != nil {
		return utils.Error(c, 400, err.Error())
	}

	return utils.Success(c, "request berhasil", todo)
}

func (h *TodoHandler) Delete(c *fiber.Ctx) error {
	id, err := c.ParamsInt("id")
	if err != nil {
		return utils.Error(c, 400, err.Error())
	}

	err = h.service.Delete(uint(id))
	if err != nil {
		return utils.Error(c, 400, err.Error())
	}

	return utils.Success(c, "request berhasil", nil)
}

func (h *TodoHandler) FindToday(c *fiber.Ctx) error {
	todo, err := h.service.FindToday()
	if err != nil {
		return utils.Error(c, 400, err.Error())
	}
	return utils.Success(c, "request berhasil", todo)
}
