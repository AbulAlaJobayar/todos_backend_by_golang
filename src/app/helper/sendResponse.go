package helper

import "github.com/gofiber/fiber/v2"

// Meta info for pagination
type Meta struct {
	Page  int `json:"page,omitempty"`
	Limit int `json:"limit,omitempty"`
	Total int `json:"total,omitempty"`
}

// ApiResponse generic structure
type ApiResponse struct {
	StatusCode int         `json:"statusCode"`
	Success    bool        `json:"success"`
	Message    string      `json:"message,omitempty"`
	Meta       *Meta       `json:"meta,omitempty"`
	Data       interface{} `json:"data,omitempty"`
}

// SendResponse sends a structured JSON response
func SendResponse(c *fiber.Ctx, statusCode int, success bool, message string, data interface{}, meta *Meta) error {
	resp := ApiResponse{
		StatusCode: statusCode,
		Success:    success,
		Message:    message,
		Data:       data,
		Meta:       meta,
	}
	return c.Status(statusCode).JSON(resp)
}
