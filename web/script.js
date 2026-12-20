// Login, session check and logout.
(() => {
  "use strict";
  const page = document.body.dataset.page;
  const $ = (selector) => document.querySelector(selector);

  async function request(path, options = {}) {
    const response = await fetch(path, {
      credentials: "same-origin",
      headers: { "Content-Type": "application/json" },
      ...options,
    });
    const data = await response.json();
    if (!response.ok) throw new Error(data.error || `Request failed (${response.status})`);
    return data;
  }

  if (page === "login") {
    window.addEventListener("pagehide", () => { $("#recovery-code").textContent = ""; });
    window.addEventListener("pageshow", (event) => { if (event.persisted) location.reload(); });
    const form = $("#auth-form");
    const status = $("#auth-status");
    form.addEventListener("submit", async (event) => {
      event.preventDefault();
      const submit = form.querySelector("button");
      submit.disabled = true;
      status.textContent = "";
      status.classList.remove("success");
      try {
        const payload = {
          identifier: $("#identifier").value.trim(),
          password: $("#password").value,
        };
        const result = await request("/api/login", {
          method: "POST",
          body: JSON.stringify(payload),
        });
        if (result.recovery_code) {
          document.querySelector("h1").textContent = "You are signed in";
          document.querySelector(".muted").hidden = true;
          form.reset();
          form.hidden = true;
          $("#recovery-code").textContent = result.recovery_code;
          $("#recovery").hidden = false;
        } else {
          location.href = "/";
        }
      } catch (error) {
        status.textContent = error.message;
      } finally {
        submit.disabled = false;
      }
    });
    return;
  }

  if (page !== "chat") return;
  let me = null;
  let selectedUser = null;
  let users = [];
  let view = "chats";
  let revision = 0;
  let socket = null;
  let leaving = false;
  let messageMap = new Map(); // Message ID => message (prevents duplicates after reconnect).

  const contacts = $("#contacts");
  const messages = $("#messages");
  const input = $("#message-input");
  const sendButton = $("#send-button");
  const status = $("#chat-status");
  const connection = $("#connection-status");

  function showStatus(message = "") {
    status.textContent = message;
  }

  function updateConnection(connected) {
    connection.textContent = connected ? "Connected to EnChat" : "Disconnected — reconnecting...";
    connection.classList.toggle("online", connected);
    sendButton.disabled = !connected || !selectedUser;
    input.disabled = !selectedUser;
  }

  function emptyView(heading, hint) {
    messages.replaceChildren();
    const box = document.createElement("div");
    box.className = "empty-state";
    const icon = document.createElement("div");
    icon.className = "empty-icon";
    icon.textContent = "✉";
    const h = document.createElement("h2");
    h.textContent = heading;
    const p = document.createElement("p");
    p.textContent = hint;
    box.append(icon, h, p);
    messages.append(box);
  }

  function renderContacts() {
    contacts.replaceChildren();
    if (!users.length) {
      const text = document.createElement("p");
      text.className = "contacts-hint";
      text.textContent = {
        chats: "Your conversations will appear here.",
        contacts: "Use Find users to save a contact.",
        find: "No matching users.",
      }[view];
      contacts.append(text);
      return;
    }
    for (const user of users) {
      const button = document.createElement("button");
      button.type = "button";
      button.className = "contact" + (selectedUser?.id === user.id ? " active" : "");
      button.title = user.username;
      const avatar = document.createElement("div");
      avatar.className = "avatar";
      avatar.textContent = user.username[0].toUpperCase();
      const label = document.createElement("span");
      label.className = "label-text";
      label.textContent = user.name;
      const handle = document.createElement("small");
      handle.className = "secondary-text";
      handle.textContent = "@" + user.username;
      label.append(handle);
      button.append(avatar, label);
      if (user.saved) {
        const presence = document.createElement("span");
        presence.className = user.online ? "presence online" : "presence";
        presence.textContent = user.online ? "Online" : "Offline";
        button.append(presence);
      }
      if (view === "find" && !user.saved) {
        const add = document.createElement("span");
        add.className = "add";
        add.textContent = "+ Add";
        button.append(add);
        button.onclick = async () => {
          try {
            await request("/api/contact", {
              method: "POST",
              body: JSON.stringify({ username: user.username }),
            });
            setView("contacts");
            selectUser(user);
          } catch (e) {
            showStatus(e.message);
          }
        };
      } else button.onclick = () => selectUser(user);
      contacts.append(button);
    }
  }

  async function refreshUsers() {
    try {
      const id = ++revision;
      const query = new URLSearchParams({ view, q: $("#search").value });
      const result = await request("/api/users?" + query);
      if (id !== revision) return; // A newer list or presence update is already on its way.
      users = result;
      renderContacts();
    } catch (error) {
      showStatus(error.message);
    }
  }

  function renderMessages() {
    messages.replaceChildren();
    const sorted = Array.from(messageMap.values()).sort((a, b) => a.id - b.id);
    if (!sorted.length) {
      emptyView("No messages yet", `Say hello to ${selectedUser.username}!`);
      return;
    }
    for (const m of sorted) {
      const bubble = document.createElement("article");
      bubble.className = "bubble" + (m.sender_id === me.id ? " mine" : "");
      const text = document.createElement("p");
      text.textContent = m.content; // Never use innerHTML for message content.
      const time = document.createElement("time");
      time.dateTime = m.created_at;
      time.textContent = new Date(m.created_at).toLocaleTimeString([], {
        hour: "2-digit",
        minute: "2-digit",
      });
      bubble.append(text, time);
      messages.append(bubble);
    }
    messages.scrollTop = messages.scrollHeight;
  }

  async function loadHistory(userID) {
    try {
      const history = await request(`/api/messages?with=${encodeURIComponent(userID)}`);
      if (!selectedUser || selectedUser.id !== userID) return;
      for (const m of history) messageMap.set(m.id, m);
      renderMessages();
    } catch (error) {
      showStatus(error.message);
    }
  }

  function selectUser(user) {
    document.body.classList.add("reading");
    selectedUser = user;
    messageMap = new Map();
    $("#peer-name").textContent = user.name;
    $("#peer-avatar").textContent = user.username[0].toUpperCase();
    input.placeholder = `Message ${user.username}...`;
    showStatus();
    updateConnection(socket?.readyState === WebSocket.OPEN);
    renderContacts();
    emptyView("Loading messages", `Opening your conversation with ${user.username}...`);
    loadHistory(user.id);
    input.focus();
  }

  function handleIncoming(message) {
    if (message.type === "presence_changed") {
      refreshUsers();
      return;
    }
    if (message.type === "error") {
      showStatus(message.message);
      return;
    }
    if (message.type !== "chat_message") return;
    if (view === "chats") refreshUsers();
    const otherID = message.sender_id === me.id ? message.receiver_id : message.sender_id;
    if (selectedUser?.id !== otherID) {
      showStatus("You have a new message. Choose a contact to read it.");
      return;
    }
    messageMap.set(message.id, message);
    renderMessages();
  }

  function connectSocket() {
    if (leaving) return;
    const scheme = location.protocol === "https:" ? "wss:" : "ws:";
    socket = new WebSocket(`${scheme}//${location.host}/ws`);
    socket.addEventListener("open", () => {
      updateConnection(true);
      showStatus();
      if (selectedUser) loadHistory(selectedUser.id); // Retrieve messages sent while offline.
    });
    socket.addEventListener("message", (event) => {
      try {
        handleIncoming(JSON.parse(event.data));
      } catch {
        showStatus("Received an invalid message");
      }
    });
    socket.addEventListener("close", (event) => {
      updateConnection(false);
      if (!leaving) {
        if (event.code === 1008) {
          location.href = "/login.html";
          return;
        }
        setTimeout(async () => {
          if (leaving) return;
          try {
            const response = await fetch("/api/me");
            if (response.status === 401 || (response.ok && (await response.json()).id !== me.id)) {
              location.replace("/login.html");
              return;
            }
          } catch { /* Retry after a network interruption. */ }
          connectSocket();
        }, 3000);
      }
    });
    socket.addEventListener("error", () => showStatus("Connection error. Retrying automatically."));
  }

  $("#message-form").addEventListener("submit", (event) => {
    event.preventDefault();
    const content = input.value.trim();
    if (!selectedUser || !content) return;
    if (socket?.readyState !== WebSocket.OPEN) {
      showStatus("Not connected yet");
      return;
    }
    // Server also checks the content length, recipient and current login.
    if (new TextEncoder().encode(content).length > 2000) {
      showStatus("Message is too long (2000 bytes maximum)");
      return;
    }
    socket.send(JSON.stringify({ type: "chat_message", receiver_id: selectedUser.id, content }));
    input.value = "";
    showStatus();
  });

  function setView(next) {
    view = next;
    $("#search").hidden = view !== "find";
    $("#list-title").textContent = { chats: "Chats", contacts: "My contacts", find: "Find users" }[
      view
    ];
    document
      .querySelectorAll("[data-view]")
      .forEach((b) => b.setAttribute("aria-pressed", String(b.dataset.view === view)));
    refreshUsers();
  }
  $("#views").onclick = (e) => {
    if (e.target.dataset.view) setView(e.target.dataset.view);
  };
  $("#search").oninput = refreshUsers;
  $("#back").onclick = () => document.body.classList.remove("reading");
  $("#refresh-users").addEventListener("click", refreshUsers);
  $("#logout").addEventListener("click", async () => {
    try {
      await request("/api/logout", { method: "POST" });
      leaving = true;
      socket?.close();
      location.href = "/login.html";
    } catch (error) {
      showStatus(error.message);
    }
  });
  window.addEventListener("pagehide", () => {
    leaving = true;
    socket?.close();
  });
  window.addEventListener("pageshow", (event) => {
    if (event.persisted) location.reload(); // Reopen the socket after Back or Forward restores the page.
  });

  (async () => {
    try {
      me = await request("/api/me");
      $("#my-name").textContent = me.username;
      await refreshUsers();
      connectSocket();
    } catch {
      location.replace("/login.html");
    }
  })();
})();
