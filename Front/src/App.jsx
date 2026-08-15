import {
BrowserRouter,
Routes,
Route,
Navigate,
} from "react-router-dom";

import { useState } from "react";

import Login from "./pages/Login";
import Register from "./pages/Register";
import Home from "./pages/Home";
import Chats from "./pages/Chats";
import Profile from "./pages/Profile";

import AppLayout from "./components/AppLayout";

function App() {
const [isLoggedIn, setIsLoggedIn] = useState(
Boolean(localStorage.getItem("token"))
);

function login() {
setIsLoggedIn(true);
}

function logout() {
localStorage.removeItem("token");
localStorage.removeItem("user_id");
localStorage.removeItem("username");


setIsLoggedIn(false);


}

return ( <BrowserRouter> <Routes>


    <Route
      path="/login"
      element={
        <Login onLogin={login} />
      }
    />

    <Route
      path="/register"
      element={
        <Register onLogin={login} />
      }
    />

    <Route
      element={
        isLoggedIn ? (
          <AppLayout onLogout={logout} />
        ) : (
          <Navigate
            to="/login"
            replace
          />
        )
      }
    >
      <Route
        path="/"
        element={<Home />}
      />

      <Route
        path="/chats"
        element={<Chats />}
      />

      <Route
        path="/profile"
        element={<Profile />}
      />
    </Route>

    <Route
      path="*"
      element={
        <Navigate
          to={
            isLoggedIn
              ? "/"
              : "/login"
          }
          replace
        />
      }
    />

  </Routes>
</BrowserRouter>


);
}

export default App;