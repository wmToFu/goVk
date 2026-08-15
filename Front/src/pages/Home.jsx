import { useEffect, useState } from "react";

export default function Home() {
const [posts, setPosts] = useState([]);
const [content, setContent] = useState("");
const [loading, setLoading] = useState(true);
const [publishing, setPublishing] = useState(false);
const [error, setError] = useState("");

const userId = localStorage.getItem("user_id");
const username =
localStorage.getItem("username") || "Пользователь";

async function loadPosts() {
try {
setLoading(true);
setError("");


  const res = await fetch(
    "https://goprojectvk.onrender.com/api/v1/posts",
    {
      headers: {
        "X-User-ID": userId || "",
      },
    }
  );

  const data = await res.json();

  if (!res.ok) {
    setError(
      data.error?.message ||
      "Не удалось загрузить публикации"
    );
    return;
  }

  setPosts(Array.isArray(data) ? data : []);
} catch (err) {
  console.error(
    "Ошибка загрузки постов:",
    err
  );

  setError(
    "Не удалось подключиться к серверу"
  );
} finally {
  setLoading(false);
}


}

useEffect(() => {
if (!userId) {
setError("Пользователь не найден");
setLoading(false);
return;
}


loadPosts();


}, [userId]);

async function createPost() {
const text = content.trim();


if (!text || publishing) {
  return;
}

if (!userId) {
  setError("Пользователь не найден");
  return;
}

try {
  setPublishing(true);
  setError("");

  const res = await fetch(
    "https://goprojectvk.onrender.com/api/v1/posts",
    {
      method: "POST",

      headers: {
        "Content-Type": "application/json",
        "X-User-ID": userId,
      },

      body: JSON.stringify({
        content: text,
      }),
    }
  );

  const data = await res.json();

  if (!res.ok) {
    setError(
      data.error?.message ||
      "Не удалось опубликовать запись"
    );
    return;
  }

  setPosts((prev) => [
    data,
    ...prev,
  ]);

  setContent("");
} catch (err) {
  console.error(
    "Ошибка создания поста:",
    err
  );

  setError(
    "Не удалось подключиться к серверу"
  );
} finally {
  setPublishing(false);
}


}

function handleKeyDown(e) {
if (
e.key === "Enter" &&
e.ctrlKey
) {
createPost();
}
}

function formatDate(dateString) {
if (!dateString) {
return "";
}


const date = new Date(dateString);

if (Number.isNaN(date.getTime())) {
  return "";
}

return date.toLocaleString(
  "ru-RU",
  {
    day: "numeric",
    month: "long",
    hour: "2-digit",
    minute: "2-digit",
  }
);


}

function getInitial(name) {
if (!name) {
return "U";
}

return name
  .charAt(0)
  .toUpperCase();


}

return ( <div className="home-page"> <main className="feed"> <section className="create-post"> <div className="create-post-header"> <div className="avatar">
{getInitial(username)} </div>


        <div className="create-post-user">
          <div className="create-post-name">
            {username}
          </div>

          <div className="create-post-status">
            Публикация для всех
          </div>
        </div>
      </div>

      <textarea
        className="post-input"
        placeholder="Что у вас нового?"
        value={content}
        onChange={(e) =>
          setContent(e.target.value)
        }
        onKeyDown={handleKeyDown}
        maxLength={1000}
      />

      <div className="create-post-footer">
        <span className="characters">
          {content.length}/1000
        </span>

        <button
          className="publish-button"
          onClick={createPost}
          disabled={
            !content.trim() ||
            publishing
          }
        >
          {publishing
            ? "Публикуем..."
            : "Опубликовать"}
        </button>
      </div>
    </section>

    {error && (
      <div className="feed-error">
        {error}
      </div>
    )}

    <div className="feed-title">
      <h2>Лента</h2>

      <button
        className="refresh-button"
        onClick={loadPosts}
        title="Обновить"
      >
        ↻
      </button>
    </div>

    {loading && (<div className="feed-loading">
        Загружаем публикации...
      </div>
    )}

    {!loading &&
      posts.length === 0 && (
        <div className="empty-feed">
          <div className="empty-icon">
            ✨
          </div>

          <h3>
            Пока здесь пусто
          </h3>

          <p>
            Опубликуйте первую запись
            и начните свою ленту.
          </p>
        </div>
      )}

    {!loading &&
      posts.length > 0 && (
        <div className="posts">
          {posts.map((post) => {
            const authorName =
              post.authorName ||
              username;

            const isMine =
              post.authorId === userId;

            return (
              <article
                className="post-card"
                key={post.id}
              >
                <div className="post-header">
                  <div className="avatar post-avatar">
                    {getInitial(
                      authorName
                    )}
                  </div>

                  <div className="post-author">
                    <div className="post-author-name">
                      {authorName}
                    </div>

                    <div className="post-date">
                      {formatDate(
                        post.createdAt
                      )}
                    </div>
                  </div>

                  {isMine && (
                    <span className="my-post">
                      Вы
                    </span>
                  )}
                </div>

                <div className="post-content">
                  {post.content}
                </div>

              </article>
            );
          })}
        </div>
      )}
  </main>
</div>


);
}