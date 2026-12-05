import { useNavigate } from "react-router";
import "./Signup.css"
import { useState } from "react";

function Signup() {
  const [Username, setUsername] = useState("");
  const [Password, setPassword] = useState("");
  const navigate = useNavigate();

  async function handleSignUp(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();

    console.log(Username, Password);
    try{
      const res = await fetch("http://localhost:8080/signup",{
        method:"POST",
        headers: {
          'Content-Type': 'application/json',
        },
        body:JSON.stringify({Username,Password})
      })

      if (res.ok) {
        //++++++++ Save authentication token

        // Redirect to login page
        navigate("/login", { replace: true });
      }
      else{
        console.log("Signup failed");
      }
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
          value={Username}
          onChange={(e) => setUsername(e.target.value)}
        />

        <input
          type="Password"
          placeholder="Password"
          value={Password}
          onChange={(e) => setPassword(e.target.value)}
        />

        <button type="submit">Sign Up</button>
      </form>
    </div>
    </>
  )
}

export default Signup;