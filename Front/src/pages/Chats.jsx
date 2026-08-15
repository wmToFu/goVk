import { useEffect, useState } from "react";

import ChatList from "../components/ChatList";
import ChatWindow from "../components/ChatWindow";

export default function Chats() {
    const [chats, setChats] = useState([]);
    const [selectedChat, setSelectedChat] = useState(null);
    const [search, setSearch] = useState("");
    const [users, setUsers] = useState([]);

    const userId = localStorage.getItem("user_id");

    async function loadChats() {
        if (!userId) {
            return;
        }

        try {
            const res = await fetch(
                "https://goprojectvk.onrender.com/api/v1/chats",
                {
                    headers: {
                        "X-User-ID": userId,
                    },
                }
            );

            const data = await res.json();

            if (res.ok) {
                setChats(data);
            }
        } catch (err) {
            console.log(
                "Ошибка загрузки чатов:",
                err
            );
        }
    }

    useEffect(() => {
        loadChats();

        const interval = setInterval(() => {
            loadChats();
        }, 3000);

        return () => {
            clearInterval(interval);
        };
    }, [userId]);

    async function searchUsers(value) {
        setSearch(value);

        if (value.trim().length < 2) {
            setUsers([]);
            return;
        }

        try {
            const res = await fetch(
                "https://goprojectvk.onrender.com/api/v1/users"
            );

            const data = await res.json();

            if (res.ok) {
                const filtered = data.filter(
                    (user) =>
                        user.username
                            .toLowerCase()
                            .includes(
                                value.toLowerCase()
                            ) &&
                        user.id !== userId
                );

                setUsers(filtered);
            }
        } catch (err) {
            console.log(
                "Ошибка поиска пользователей:",
                err
            );
        }
    }

    async function createDirectChat(otherUser) {
        if (!otherUser?.id) {
            return;
        }

        try {
            const res = await fetch(
                "https://goprojectvk.onrender.com/api/v1/chats/direct",
                {
                    method: "POST",
                    headers: {
                        "Content-Type":
                            "application/json",
                        "X-User-ID": userId,
                    },
                    body: JSON.stringify({
                        userId: otherUser.id,
                    }),
                }
            );

            const data = await res.json();

            if (!res.ok) {
                alert(
                    data.error?.message ||
                        "Ошибка создания чата"
                );
                return;
            }

            const chat = {
                ...data,
                otherUser: otherUser,
            };

            setChats((prev) => {
                const exists = prev.some(
                    (item) => item.id === chat.id
                );

                if (exists) {
                    return prev.map((item) =>
                        item.id === chat.id
                            ? {
                                  ...item,
                                  otherUser:
                                      otherUser,
                              }
                            : item
                    );
                }

                return [chat, ...prev];
            });

            setSelectedChat(chat);
            setSearch("");
            setUsers([]);
        } catch (err) {
            console.log(
                "Ошибка создания чата:",
                err
            );
        }
    }

    return (<>
        

            <div className="chat-layout">
                <aside className="chat-list">
                    <div className="search-box">
                        <input
                            placeholder="Поиск пользователей"
                            value={search}
                            onChange={(e) =>
                                searchUsers(
                                    e.target.value
                                )
                            }
                        />

                        {users.map((user) => (
                            <div
                                key={user.id}
                                className="chat-item"
                                onClick={() =>
                                    createDirectChat(
                                        user
                                    )
                                }
                            >
                                <div className="chat-user-avatar">
                                    {user.username
                                        .charAt(0)
                                        .toUpperCase()}
                                </div>

                                <span>
                                    {user.username}
                                </span>
                            </div>
                        ))}
                    </div>

                    <div className="chat-list-header">
                        <h3>Мои чаты</h3>

                        <button
                            type="button"
                            onClick={loadChats}
                        >
                            ↻
                        </button>
                    </div>

                    <ChatList
                        chats={chats}
                        selectChat={setSelectedChat}
                    />
                </aside>

                <ChatWindow
                    chat={selectedChat}
                />
            </div>
        </>
    );
}