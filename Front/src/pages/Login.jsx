import { useState } from "react";
import { useNavigate, Link } from "react-router-dom";

export default function Login({ onLogin }) {
const navigate = useNavigate();

const [username, setUsername] = useState("");
const [password, setPassword] = useState("");
const [loading, setLoading] = useState(false);
const [error, setError] = useState("");

async function handleLogin(e) {
e.preventDefault();


if (loading) {
  return;
}

try {
  setLoading(true);
  setError("");

  const res = await fetch(
    "https://goprojectvk.onrender.com/api/v1/auth/login",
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

  console.log("Ответ сервера:", {
    status: res.status,
    data,
  });

  if (!res.ok) {
    setError(
      data.error?.message ||
      "Неверный логин или пароль"
    );
    return;
  }

  localStorage.setItem(
    "token",
    data.token
  );

  localStorage.setItem(
    "user_id",
    data.userId
  );

  localStorage.setItem(
    "username",
    data.username
  );

  console.log(
    "Успешный вход:",
    data
  );

  onLogin();

  navigate("/chats", {
    replace: true,
  });

} catch (err) {
  console.error(
    "Ошибка входа:",
    err
  );

  setError(
    "Не удалось подключиться к серверу"
  );
} finally {
  setLoading(false);
}


}

return ( <div className="page"> <form
     className="card"
     onSubmit={handleLogin}
   > <h1>Вход</h1>


    {error && (
      <div className="auth-error">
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
      required
    />

    <input
      type="password"
      placeholder="Пароль"
      value={password}
      onChange={(e) =>
        setPassword(e.target.value)
      }
      required
    />

    <button
      type="submit"
      disabled={loading}
    >
      {loading
        ? "Входим..."
        : "Войти"}
    </button>

    <Link to="/register">
      Нет аккаунта?
    </Link>
  </form>
</div>


);
}