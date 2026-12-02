import "./Signup.css"
import { useState } from "react";

function Signup() {
  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");

  function handleSignUp(e: React.ChangeEvent) {
    e.preventDefault();

    console.log(username, password);
    try{
      const res = fetch("localhost:8080/signup",{
        method:"POST",
        headers: {
          'Content-Type': 'application/json',
        },
        body:JSON.stringify({username,password})
      })
  }
  catch (err) {
      console.log(err instanceof Error ? err.message : 'An error occurred during signup');
  }
    
  }
  return (
    <>
    <div id="box" >
       <h1 style={{ textAlign:"center"}}>Sign Up</h1>

      <form onSubmit={handleSignUp} id="form-box">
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

        <button type="submit">Sign Up</button>
      </form>
    </div>
    </>
  )
}

export default Signup;