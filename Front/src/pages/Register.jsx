import { useState } from "react";
import { useNavigate, Link } from "react-router-dom";

export default function Register() {
const navigate = useNavigate();

const [username, setUsername] = useState("");
const [password, setPassword] = useState("");
const [error, setError] = useState("");
const [loading, setLoading] = useState(false);

async function handleRegister(e) {
e.preventDefault();


setError("");
setLoading(true);

try {
  const res = await fetch(
    "https://goprojectvk.onrender.com/api/v1/auth/register",
    {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        username,
        password,
      }),
    }
  );

  const data = await res.json();

  if (!res.ok) {
    setError(
      data.error?.message ||
      "Ошибка регистрации"
    );
    return;
  }

  localStorage.setItem("token", data.token);
  localStorage.setItem("user_id", data.userId);
  localStorage.setItem("username", data.username);

  navigate("/chats");
} catch (err) {
  console.error(err);

  setError(
    "Не удалось подключиться к серверу"
  );
} finally {
  setLoading(false);
}


}

return ( <div className="page"> <form
     className="card"
     onSubmit={handleRegister}
   > <h1>Регистрация</h1>


    {error && (
      <div className="error">
        {error}
      </div>
    )}

    <input
      type="text"
      placeholder="Имя пользователя"
      value={username}
      onChange={(e) =>
        setUsername(e.target.value)
      }
      minLength={3}
      required
    />

    <input
      type="password"
      placeholder="Пароль"
      value={password}
      onChange={(e) =>
        setPassword(e.target.value)
      }
      minLength={6}
      required
    />

    <button
      type="submit"
      disabled={loading}
    >
      {loading
        ? "Регистрация..."
        : "Зарегистрироваться"}
    </button>

    <p>
      Уже есть аккаунт?{" "}

      <Link to="/login">
        Войти
      </Link>
    </p>
  </form>
</div>


);
}