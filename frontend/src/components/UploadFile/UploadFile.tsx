
import { useState } from "react";
import type { ChangeEvent } from "react";
import "./UploadFile.css"

function FileUpload() {

    const [file, setFile] = useState<File | null>(null);
    const [Message,setMessage]=useState("");

    const handleFileChange = (
        event: ChangeEvent<HTMLInputElement>
    ): void => {
        const selectedFile = event.target.files?.[0];

        if (selectedFile) {
            setFile(selectedFile);
        }
    };

    const uploadFile =async ( ):Promise<void>=>{
        if (!file) {
            setMessage("Please select a file first");
            return;
        }
        const formData = new FormData();
        formData.append("file", file);
        try {
            const response = await fetch(
                "http://localhost:8080/user/upload",
                {
                    method: "POST",
                    body: formData,
                    credentials:"include"
                }
            );
            if (!response.ok) {
                throw new Error("Upload failed");
            }

            const result = await response.json();

            setMessage(result.message);
            setFile(null);

        } catch (error) {
            setMessage(
                error instanceof Error
                    ? error.message
                    : "Something went wrong"
            );
        } 
    }

    return (
        <div id="grandbox">
            <label htmlFor="file-upload" className="upload-box">

              <div className="file-add">
                {!file && <><div style={ {fontSize:"108px", color:"rgb(119, 109, 103)"} }>+</div>
                  Click to select file
                  </>
                }
                {file && <span>{file.name}</span>}
              </div>

                

                <input
                    id="file-upload"
                    type="file"
                    hidden
                    onChange={handleFileChange}
                />
            </label>
            <div>
              {file && (
                  <button onClick={() => setFile(null)}>
                    Remove file
                  </button>
              )}
              {file && (
                  <button onClick= {uploadFile}>
                    Upload file
                  </button>
              )}
            </div>
        </div>
    );
}

export default FileUpload;
