package image

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// UploadImage godoc
// @Summary      Upload one or more images
// @Description  Upload one or more image files to storage (JPEG, PNG, GIF, WebP, max 10MB each)
// @Tags         images
// @Accept       multipart/form-data
// @Produce      json
// @Security     ApiKeyAuth
// @Param        files formData file true "Image file(s), field name: files"
// @Success      201 {object} dto.UploadImagesResponse
// @Failure      400 {object} dto.MessageResponse
// @Failure      401 {object} dto.MessageResponse
// @Failure      500 {object} dto.MessageResponse
// @Router       /images/upload [post]
func (h *Handler) UploadImage(c *gin.Context) {
	ctx := c.Request.Context()

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "failed to parse form data"})
		return
	}

	files := form.File["files"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"message": "at least one file is required"})
		return
	}

	// 单张图片返回单个结果
	if len(files) == 1 {
		resp, statusCode, err := h.imageSrv.UploadImage(ctx, files[0])
		if err != nil {
			c.JSON(statusCode, gin.H{"message": err.Error()})
			return
		}
		c.JSON(statusCode, resp)
		return
	}

	// 多张图片返回批量结果
	resp, statusCode, err := h.imageSrv.UploadImages(ctx, files)
	if err != nil {
		c.JSON(statusCode, gin.H{"message": err.Error()})
		return
	}
	c.JSON(statusCode, resp)
}
