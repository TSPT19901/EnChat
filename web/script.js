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
  const status = $("#chat-status");
  function showStatus(message = "") {
    status.textContent = message;
  }

  $("#logout").addEventListener("click", async () => {
    try {
      await request("/api/logout", { method: "POST" });
      location.href = "/login.html";
    } catch (error) {
      showStatus(error.message);
    }
  });
  (async () => {
    try {
      me = await request("/api/me");
      $("#my-name").textContent = me.username;
    } catch {
      location.replace("/login.html");
    }
  })();
})();

// Prevent the Back button from displaying an old code.
window.addEventListener("pagehide", () => {
  const code = document.querySelector("#recovery-code");
  if (code) code.textContent = "";
});
window.addEventListener("pageshow", (event) => {
  if (event.persisted) location.reload();
});
