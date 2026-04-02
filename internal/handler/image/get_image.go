package image

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
)

// GetImage godoc
// @Summary      Get an image
// @Description  Retrieve an uploaded image by its object key (public access)
// @Tags         images
// @Produce      octet-stream
// @Param        key path string true "Object key"
// @Success      200 {file} binary
// @Failure      404 {object} dto.MessageResponse
// @Failure      500 {object} dto.MessageResponse
// @Router       /images/{key} [get]
func (h *Handler) GetImage(c *gin.Context) {
	var (
		ctx       = c.Request.Context()
		objectKey = c.Param("key")
	)

	obj, contentType, size, statusCode, err := h.imageSrv.GetImage(ctx, objectKey)
	if err != nil {
		c.JSON(statusCode, gin.H{"message": err.Error()})
		return
	}
	defer obj.Close()

	c.Header("Content-Type", contentType)
	c.Header("Content-Length", string(rune(size)))
	c.Status(http.StatusOK)
	io.Copy(c.Writer, obj)
}
