package handler
import (
	"net/http"
	"github.com/gin-gonic/gin"
	"os"
	"github.com/AnmolKothari22/Hoarder/internal/service"
	//"fmt"
	
)

func (h *UserHandler)UploadHandler(c *gin.Context){
	c.Request.Body = http.MaxBytesReader(c.Writer,c.Request.Body,1<<20)

	//extract headers
	fileHeader,err:=c.FormFile("file")
	if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{
            "error": "File not provided or invalid upload",
        })
        return
    }

	// Open the uploaded file
    src, err := fileHeader.Open()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Unable to read uploaded file",
        })
        return
    }
    defer src.Close()
	
	// Create uploads directory if it doesn't exist
    uploadDir := "../../upload_file_test"

    if err := os.MkdirAll(uploadDir, 0750); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Unable to create upload directory",
        })
        return
    }

    //passing copying task to service
	service.UploadService(uploadDir,c,&src,fileHeader)
}