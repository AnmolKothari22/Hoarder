import { useNavigate } from "react-router";
import "./Login.css"
import { useState } from "react";
import { useAuth } from "../../context/AuthContext";

function Login() {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const navigate = useNavigate();
  const { checkAuthentication } = useAuth();

  async function handleLogin(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();

    console.log(username, password);
    try{
      const res =await fetch("http://localhost:8080/login",{
        method:"POST",
        headers: {
          'Content-Type': 'application/json',
        },
        credentials: "include",
        body:JSON.stringify({username,password})
      })
      if(res.ok){
        console.log("okkk res received")
        await checkAuthentication();
        navigate("/", { replace: true });
      }
      else{
        console.log("Login failed");
      }
    }

    catch (err) {
      console.log(err instanceof Error ? err.message : 'An error occurred');
    }

    
  }


  return (
    <>
    <div id="box" >
       <h1 style={{ textAlign:"center"}}>Login</h1>

      <form onSubmit={handleLogin} id="form-box">
        <input
          type="text"
          placeholder="Username"
          value={username}
          onChange={(e) => setUsername(e.target.value)}
        />

        <input
          type="password"
          placeholder="Password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />

        <button type="submit">Login</button>
      </form>
    </div>
    </>
  )
}

export default Login;