(() => {
  "use strict";

  const page = document.body.dataset.page;

  const $ = (selector) => document.querySelector(selector);

  // Send requests to our Go server.
  async function request(path, options = {}) {
    const response = await fetch(path, {
      credentials: "same-origin",
      headers: {
        "Content-Type": "application/json"
      },
      ...options
    });

    const data = await response.json();

    if (!response.ok) {
      throw new Error(
        data.error || `Request failed (${response.status})`
      );
    }

    return data;
  }

  // Login page.
  if (page === "login") {
    const form = $("#auth-form");
    const status = $("#auth-status");

    form.addEventListener("submit", async (event) => {
      event.preventDefault();

      const submit = form.querySelector("button");

      submit.disabled = true;
      status.textContent = "";

      try {
        const payload = {
          identifier: $("#identifier").value.trim(),
          password: $("#password").value
        };

        await request("/api/login", {
          method: "POST",
          body: JSON.stringify(payload)
        });

        location.href = "/";

      } catch (error) {
        status.textContent = error.message;
      } finally {
        submit.disabled = false;
      }
    });

    return;
  }

  // Logged-in account page.
  if (page !== "chat") return;

  let me = null;
  const status = $("#chat-status");

  function showStatus(message = "") {
    status.textContent = message;
  }

  // Logout.
  $("#logout").addEventListener("click", async () => {
    try {
      await request("/api/logout", {
        method: "POST"
      });

      location.href = "/login.html";

    } catch (error) {
      showStatus(error.message);
    }
  });

  // Check the current session.
  (async () => {
    try {
      me = await request("/api/me");

      $("#my-name").textContent = me.username;

    } catch {
      location.replace("/login.html");
    }
  })();
})();
