import "./Login.css"
import { useState } from "react";

function Login() {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");

  function handleLogin(e: React.FormEvent) {
    e.preventDefault();

    console.log(username, password);
    try{
      const res = fetch("localhost:8080/login",{
        method:"POST",
        headers: {
          'Content-Type': 'application/json',
        },
        body:JSON.stringify({username,password})
      })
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