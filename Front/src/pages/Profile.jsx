import { useState } from "react";
import { Link, useNavigate } from "react-router-dom";

export default function Profile() {
    const navigate = useNavigate();

    const userId = localStorage.getItem("user_id");
    const currentUsername =
        localStorage.getItem("username") || "Пользователь";

    const [username, setUsername] = useState(currentUsername);
    const [password, setPassword] = useState("");
    const [confirmPassword, setConfirmPassword] = useState("");

    const [usernameLoading, setUsernameLoading] = useState(false);
    const [passwordLoading, setPasswordLoading] = useState(false);

    const [usernameMessage, setUsernameMessage] = useState("");
    const [passwordMessage, setPasswordMessage] = useState("");

    async function updateUsername() {
        const value = username.trim();

        if (!value) {
            setUsernameMessage("Введите новое имя");
            return;
        }

        if (!userId) {
            setUsernameMessage("Пользователь не найден");
            return;
        }

        try {
            setUsernameLoading(true);
            setUsernameMessage("");

            const res = await fetch(
                "https://goprojectvk.onrender.com/api/v1/users/me/username",
                {
                    method: "PATCH",
                    headers: {
                        "Content-Type": "application/json",
                        "X-User-ID": userId,
                    },
                    body: JSON.stringify({
                        username: value,
                    }),
                }
            );

            const data = await res.json();

            if (!res.ok) {
                setUsernameMessage(
                    data.error?.message ||
                    "Не удалось изменить имя"
                );
                return;
            }

            localStorage.setItem("username", data.username);
            setUsername(data.username);
            setUsernameMessage("Имя успешно изменено");
        } catch (err) {
            console.error("Ошибка изменения имени:", err);
            setUsernameMessage("Не удалось подключиться к серверу");
        } finally {
            setUsernameLoading(false);
        }
    }

    async function updatePassword() {
        if (!password) {
            setPasswordMessage("Введите новый пароль");
            return;
        }

        if (password.length < 6) {
            setPasswordMessage(
                "Пароль должен содержать минимум 6 символов"
            );
            return;
        }

        if (password !== confirmPassword) {
            setPasswordMessage("Пароли не совпадают");
            return;
        }

        if (!userId) {
            setPasswordMessage("Пользователь не найден");
            return;
        }

        try {
            setPasswordLoading(true);
            setPasswordMessage("");

            const res = await fetch(
                "https://goprojectvk.onrender.com/api/v1/users/me/password",
                {
                    method: "PATCH",
                    headers: {
                        "Content-Type": "application/json",
                        "X-User-ID": userId,
                    },
                    body: JSON.stringify({
                        password: password,
                    }),
                }
            );

            const data = await res.json();

            if (!res.ok) {
                setPasswordMessage(
                    data.error?.message ||
                    "Не удалось изменить пароль"
                );
                return;
            }

            setPassword("");
            setConfirmPassword("");
            setPasswordMessage("Пароль успешно изменён");
        } catch (err) {
            console.error("Ошибка изменения пароля:", err);
            setPasswordMessage("Не удалось подключиться к серверу");
        } finally {
            setPasswordLoading(false);
        }
    }

    function logout() {
        localStorage.removeItem("token");
        localStorage.removeItem("user_id");
        localStorage.removeItem("userId");
        localStorage.removeItem("username");

        navigate("/login");
    }

return (
    <div className="home-page">
        <main className="feed">
            <section className="create-post profile-card">

                <h2>Профиль</h2>

                <p>
                    <b>Текущее имя:</b> {currentUsername}
                </p>

                <div className="profile-form">

                    <div className="profile-input-wrap">
                        <input
                            type="text"
                            placeholder="Новое имя"
                            value={username}
                            onChange={(e) => {
                                setUsername(e.target.value);
                                setUsernameMessage("");
                            }}
                        />
                    </div>

                    <div className="profile-button-wrap">
                        <button
                            type="button"
                            className="publish-button"
                            onClick={updateUsername}
                            disabled={usernameLoading}
                        >
                            {usernameLoading
                                ? "Сохраняем..."
                                : "Изменить имя"}
                        </button>
                    </div>

                    {usernameMessage && (
                        <p>{usernameMessage}</p>
                    )}

                    <h3>Смена пароля</h3>

                    <div className="profile-input-wrap">
                        <input
                            type="password"
                            placeholder="Новый пароль"
                            value={password}
                            onChange={(e) => {
                                setPassword(e.target.value);
                                setPasswordMessage("");
                            }}
                        />
                    </div>

                    <div className="profile-input-wrap">
                        <input
                            type="password"
                            placeholder="Повторите пароль"
                            value={confirmPassword}
                            onChange={(e) => {
                                setConfirmPassword(e.target.value);
                                setPasswordMessage("");
                            }}
                        />
                    </div>

                    <div className="profile-button-wrap">
                        <button
                            type="button"
                            className="publish-button"
                            onClick={updatePassword}
                            disabled={passwordLoading}
                        >
                            {passwordLoading
                                ? "Сохраняем..."
                                : "Изменить пароль"}
                        </button>
                    </div>

                    {passwordMessage && (
                        <p>{passwordMessage}</p>
                    )}

                    <div className="profile-logout-wrap">
                        <button
                            type="button"
                            className="publish-button"
                            onClick={logout}
                        >
                            Выйти
                        </button>
                    </div>

                </div>

            </section>
        </main>
    </div>
);
}