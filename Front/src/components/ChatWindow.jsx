import { useEffect, useRef, useState } from "react";
import Message from "./Message";
import { connectChatSocket } from "../data/socket";

export default function ChatWindow({ chat }) {
    const [messages, setMessages] = useState([]);
    const [text, setText] = useState("");

    const userId = localStorage.getItem("user_id");

    const messagesEndRef = useRef(null);

    function scrollToBottom() {
        setTimeout(() => {
            messagesEndRef.current?.scrollIntoView({
                behavior: "smooth",
            });
        }, 100);
    }

    useEffect(() => {
        if (!chat || !userId) {
            return;
        }

        async function loadMessages() {
               const res = await fetch(
                    `https://goprojectvk.onrender.com/api/v1/chats/${chat.id}/messages`,
                    {
                        headers: {
                            "X-User-ID": userId,
                        },
                    }
                );     try {
        

                const data = await res.json();

                console.log("Сообщения:", data);

                if (res.ok) {
                    setMessages([...data].reverse());
                    scrollToBottom();
                }
            } catch (err) {
                console.log(
                    "Ошибка загрузки сообщений",
                    err
                );
            }
        }

        loadMessages();
    }, [chat, userId]);

    useEffect(() => {
        if (!chat) {
            return;
        }

        const socket = connectChatSocket(
            chat.id,
            (event) => {
                if (event.type === "message.created") {
                    setMessages((prev) => {
                        const exists = prev.some(
                            (message) =>
                                message.id === event.data.id
                        );

                        if (exists) {
                            return prev;
                        }

                        return [
                            ...prev,
                            event.data,
                        ];
                    });

                    scrollToBottom();
                }

                if (event.type === "message.updated") {
                    setMessages((prev) =>
                        prev.map((message) =>
                            message.id === event.data.id
                                ? event.data
                                : message
                        )
                    );
                }

                if (event.type === "message.deleted") {
                    setMessages((prev) =>
                        prev.map((message) =>
                            message.id === event.data.id
                                ? event.data
                                : message
                        )
                    );
                }
            }
        );

        return () => {
            socket.close();
        };
    }, [chat]);

    async function sendMessage() {
        const value = text.trim();

        if (!value || !chat) {
            return;
        }

        try {
            const res = await fetch(
                `https://goprojectvk.onrender.com/api/v1/chats/${chat.id}/messages`,
                {
                    method: "POST",
                    headers: {
                        "Content-Type":
                            "application/json",
                        "X-User-ID": userId,
                    },
                    body: JSON.stringify({
                        text: value,
                    }),
                }
            );

            const data = await res.json();

            console.log("Отправлено:", data);

            if (res.ok) {
                setText("");
            }
        } catch (err) {
            console.log(
                "Ошибка отправки сообщения:",
                err
            );
        }
    }

    async function editMessage(
        messageId,
        newText
    ) {
        const value = newText.trim();

        if (!value) {
            return;
        }

        try {
            const res = await fetch(
                `https://goprojectvk.onrender.com/api/v1/messages/${messageId}`,
                {
                    method: "PATCH",
                    headers: {
                        "Content-Type":
                            "application/json",
                        "X-User-ID": userId,
                    },
                    body: JSON.stringify({
                        text: value,
                    }),
                }
            );

            const data = await res.json();

            console.log(
                "Изменение сообщения:",
                data
            );

            if (!res.ok) {
                console.log(
                    "Ошибка изменения:",
                    data
                );
            }
        } catch (err) {
            console.log(
                "Ошибка изменения сообщения:",
                err
            );
        }
    }

    async function deleteMessage(messageId) {
        try {
            const res = await fetch(
                `https://goprojectvk.onrender.com/api/v1/messages/${messageId}`,
                {
                    method: "DELETE",
                    headers: {
                        "X-User-ID": userId,
                    },
                }
            );

            const data = await res.json();

            console.log(
                "Удаление сообщения:",
                data
            );

            if (!res.ok) {
                console.log(
                    "Ошибка удаления:",
                    data
                );
            }
        } catch (err) {
            console.log(
                "Ошибка удаления сообщения:",
                err
            );
        }
    }

    if (!chat) {
        return (
            <div className="chat-window">
                <div className="messages">
                    Выберите чат
                </div>
            </div>
        );
    }

    return (
        <div className="chat-window">
            <div className="messages">
                {messages.map((message) => (
                    <Message
                        key={message.id}
                        message={message}
                        mine={
                            message.senderId === userId
                        }
                        onEdit={editMessage}
                        onDelete={deleteMessage}
                    />
                ))}

                <div ref={messagesEndRef} />
            </div>

            <div className="send">
                <input
                    placeholder="Введите сообщение..."
                    value={text}
                    onChange={(e) =>
                        setText(e.target.value)
                    }
                    onKeyDown={(e) => {
                        if (
                            e.key === "Enter" &&
                            !e.shiftKey
                        ) {
                            e.preventDefault();
                            sendMessage();
                        }
                    }}
                />

                <button onClick={sendMessage}>
                    Отправить
                </button>
            </div>
        </div>
    );
}