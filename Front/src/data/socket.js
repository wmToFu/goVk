export function connectChatSocket(chatId, onMessage) {
    const socket = new WebSocket(
        `wss://goprojectvk.onrender.com/api/v1/ws/chats/${chatId}`
    );

    socket.onmessage = (event) => {
        try {
            const data = JSON.parse(event.data);
            onMessage(data);
        } catch (err) {
            console.log("Ошибка обработки WS", err);
        }
    };

    return socket;
}