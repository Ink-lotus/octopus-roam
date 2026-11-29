package resp

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/looplj/axonhub/llm"
	"github.com/looplj/axonhub/llm/transformer/gemini"
)

type ResponseStruct struct {
	Code    int         `json:"code" example:"200"`
	Message string      `json:"message" example:"success"`
	Data    interface{} `json:"data,omitempty"`
}

func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, ResponseStruct{
		Code:    http.StatusOK,
		Message: "success",
		Data:    data,
	})
}

func Error(c *gin.Context, code int, err string) {
	c.AbortWithStatusJSON(code, ResponseStruct{
		Code:    code,
		Message: err,
	})
}

func GeminiError(c *gin.Context, code int, message string) {
	e := gemini.NewInboundTransformer().TransformError(c.Request.Context(), &llm.ResponseError{
		StatusCode: code, Detail: llm.ErrorDetail{Message: message},
	})
	c.Data(e.StatusCode, "application/json", e.Body)
	c.Abort()
}
