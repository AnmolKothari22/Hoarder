package service

import (
	"net/http"
	"os"
	"github.com/gin-gonic/gin"
	"io"
	"mime/multipart"

)

func UploadService(uploadDir string, c *gin.Context , src *multipart.File, fileHeader *multipart.FileHeader){
	
	  // Generate a unique filename instead of trusting user's filename
    dst, err := os.CreateTemp(uploadDir, "upload-*")
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Unable to create file",
        })
        return
    }

    // Remove incomplete files if something goes wrong
    success := false
    defer func() {
        dst.Close()
        if !success {
            os.Remove(dst.Name())
        }
    }()

    // Copy uploaded file into destination
    _, err = io.Copy(dst, *src)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "Unable to save file",
        })
        return
    }

    success = true

    c.JSON(http.StatusOK, gin.H{
        "message": "File uploaded successfully",
        "filename": dst.Name(),
        "originalName": fileHeader.Filename,
    })
	

}