export default function ChatList({
    chats,
    selectChat,
}) {
    return (
        <div className="chat-list-items">
            {chats.map((chat) => {
                const username =
                    chat.otherUser?.username ||
                    chat.title ||
                    "Личный чат";

                return (
                    <div
                        key={chat.id}
                        className="chat-item"
                        onClick={() =>
                            selectChat(chat)
                        }
                    >
                        <div className="chat-user-avatar">
                            {username
                                .charAt(0)
                                .toUpperCase()}
                        </div>

                        <div className="chat-item-content">
                            <div className="chat-name">
                                {username}
                            </div>

                            <div className="chat-info">
                                Нажмите, чтобы открыть
                            </div>
                        </div>
                    </div>
                );
            })}
        </div>
    );
}