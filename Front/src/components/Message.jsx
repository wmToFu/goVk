import { useEffect, useRef, useState } from "react";

export default function Message({
    message,
    mine,
    onEdit,
    onDelete,
}) {
    const [menuOpen, setMenuOpen] = useState(false);
    const [editing, setEditing] = useState(false);
    const [text, setText] = useState(message.text);

    const menuRef = useRef(null);

    useEffect(() => {
        function handleClickOutside(event) {
            if (
                menuRef.current &&
                !menuRef.current.contains(event.target)
            ) {
                setMenuOpen(false);
            }
        }

        document.addEventListener(
            "mousedown",
            handleClickOutside
        );

        return () => {
            document.removeEventListener(
                "mousedown",
                handleClickOutside
            );
        };
    }, []);

    useEffect(() => {
        setText(message.text);
    }, [message.text]);

    function saveEdit() {
        const value = text.trim();

        if (!value) {
            return;
        }

        onEdit(message.id, value);
        setEditing(false);
        setMenuOpen(false);
    }

    function cancelEdit() {
        setText(message.text);
        setEditing(false);
    }

    function handleDelete() {
        setMenuOpen(false);

        if (
            window.confirm(
                "Удалить это сообщение?"
            )
        ) {
            onDelete(message.id);
        }
    }

    const deleted = Boolean(message.deletedAt);

    return (
        <div
            className={`message-wrapper ${
                mine ? "mine" : "other"
            }`}
        >
            <div
                className={`message ${
                    mine ? "mine" : "other"
                } ${
                    deleted ? "deleted" : ""
                }`}
            >
                {editing ? (
                    <div className="message-edit">
                        <input
                            value={text}
                            onChange={(e) =>
                                setText(e.target.value)
                            }
                            onKeyDown={(e) => {
                                if (e.key === "Enter") {
                                    e.preventDefault();
                                    saveEdit();
                                }

                                if (e.key === "Escape") {
                                    cancelEdit();
                                }
                            }}
                            autoFocus
                        />

                        <div className="message-edit-actions">
                            <button
                                type="button"
                                onClick={saveEdit}
                            >
                                Сохранить
                            </button>

                            <button
                                type="button"
                                onClick={cancelEdit}
                            >
                                Отмена
                            </button>
                        </div>
                    </div>
                ) : (
                    <>
                        <div className="message-content-row">
                            <div className="message-text">
                                {message.text}
                            </div>

                            {mine && !deleted && (
                                <div
                                    className="message-menu"
                                    ref={menuRef}
                                >
                                    <button
                                        type="button"
                                        className="message-menu-button"
                                        onClick={() =>
                                            setMenuOpen((prev) =>
                                                    !prev
                                            )
                                        }
                                    >
                                        ⋮
                                    </button>

                                    {menuOpen && (
                                        <div className="message-dropdown">
                                            <button
                                                type="button"
                                                onClick={() => {
                                                    setEditing(
                                                        true
                                                    );
                                                    setMenuOpen(
                                                        false
                                                    );
                                                }}
                                            >
                                                Изменить
                                            </button>

                                            <button
                                                type="button"
                                                className="delete-action"
                                                onClick={
                                                    handleDelete
                                                }
                                            >
                                                Удалить
                                            </button>
                                        </div>
                                    )}
                                </div>
                            )}
                        </div>

                        {message.editedAt &&
                            !deleted && (
                                <div className="message-edited">
                                    изменено
                                </div>
                            )}
                    </>
                )}
            </div>
        </div>
    );
}