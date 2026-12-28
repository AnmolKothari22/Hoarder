
import { Outlet } from "react-router";
import NavBar from "../components/NavBar/NavBar";
import "./MainLayout.css"

function MainLayout() {

  // Menu data passed through props
  const menuItems = [
    { label: "Home", path: "/" },
    { label: "About", path: "/About" },
    { label: "Login", path: "/Login" }
  ];

  return (
    <>
      <h1 id="headBanner">HoarderDB</h1>
      <NavBar
        title="My Website"
        menuItems={menuItems}
      />

      {/* Current page renders here */}
      
        <Outlet />

      <footer >
       Copyright @ 2026 My Website
      </footer>

    </>
  );
}

export default MainLayout;
