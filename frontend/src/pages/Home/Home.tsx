import "./Home.css"
import { useEffect } from "react";
import { useState } from "react";
import UploadFile from "../../components/UploadFile/UploadFile";
import Folder from "../../components/Folder/Folder" 
function Home() {
  const [Name,setName]=useState("pizza");
  const [Filenames,setFilenames]=useState<string[]>([]);

  async function fetchUserFilename () {
    try{
      const res = await fetch("http://localhost:8080/user/home",{
      method:"POST",
      headers: {
          'Content-Type': 'application/json',
      },
      credentials: "include",
      })
      console.log(res.body)
      if (!res.ok) {
          throw new Error("Failed to fetch data");
      }
      const data = await res.json();
      console.log("data is ",data.user, "filename is ",data.filenames);
      setName(data.user);
      setFilenames(data.filenames)
    }
    catch(err){
      console.log(err);
    }

  }

  useEffect(()=>{
    fetchUserFilename();
  },[]);

  
  return (
      <>
      <h1>Welcome {Name}</h1>
      
      <div className="folderContainer">
        {Filenames.map((filename) => (
          <Folder key={filename} name={filename} />
        ))}
        
      <UploadFile onUploaded={fetchUserFilename}/>
      </div>

      </>

    );
}

export default Home;