import { NavLink, Outlet, useNavigate } from "react-router-dom";

export default function AppLayout() {
    const navigate = useNavigate();

    const userId = localStorage.getItem("userId");
    const username =
        localStorage.getItem("username") || "Пользователь";

    function getInitial(name) {
        if (!name) {
            return "U";
        }

        return name.charAt(0).toUpperCase();
    }

    function handleLogout() {
        localStorage.removeItem("token");
        localStorage.removeItem("userId");
        localStorage.removeItem("username");

        navigate("/login", { replace: true });

        window.location.reload();
    }

    return (
        <div className="app-layout">

            <aside className="sidebar">

                {/* Логотип */}

                <div className="sidebar-logo">
                    <div className="logo-mark">
                        g
                    </div>

                    <span>
                        goVK
                    </span>
                </div>

                {/* Навигация */}

                <nav className="sidebar-navigation">

                    <NavLink
                        to="/"
                        end
                        className={({ isActive }) =>
                            `sidebar-link ${
                                isActive ? "active" : ""
                            }`
                        }
                    >
                        <span className="sidebar-icon">
                            📰
                        </span>

                        <span>
                            Лента
                        </span>
                    </NavLink>

                    <NavLink
                        to="/chats"
                        className={({ isActive }) =>
                            `sidebar-link ${
                                isActive ? "active" : ""
                            }`
                        }
                    >
                        <span className="sidebar-icon">
                            💬
                        </span>

                        <span>
                            Чаты
                        </span>
                    </NavLink>

                    <NavLink
                        to="/profile"
                        className={({ isActive }) =>
                            `sidebar-link ${
                                isActive ? "active" : ""
                            }`
                        }
                    >
                        <span className="sidebar-icon">
                            👤
                        </span>

                        <span>
                            Профиль
                        </span>
                    </NavLink>

                </nav>


                <div className="sidebar-bottom">


                    <div
                        className="sidebar-user"
                        onClick={() => navigate("/profile")}
                    >

                        <div className="sidebar-avatar">
                            {getInitial(username)}
                        </div>

                        <div className="sidebar-user-info">

                            <div className="sidebar-username">
                                {username}
                            </div>

                            <div className="sidebar-user-status">
                                В сети
                            </div>

                        </div>

                    </div>


                    <button
                        className="logout-button"
                        onClick={handleLogout}>
                        <span className="sidebar-icon">
                            ⇥
                        </span>

                        <span>
                            Выйти
                        </span>
                    </button>

                </div>

            </aside>



            <main className="app-content">

                <Outlet />

            </main>

        </div>
    );
}
