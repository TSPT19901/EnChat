const form = document.querySelector("#form");
const statusLine = document.querySelector("#status");
const reset = document.body.dataset.page === "reset";

form.onsubmit = async (event) => {
  event.preventDefault();
  const button = form.querySelector("button");
  button.disabled = true;
  statusLine.textContent = "";
  try {
    const response = await fetch(reset ? "/api/reset" : "/api/register", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(Object.fromEntries(new FormData(form))),
    });
    const result = await response.json();
    if (!response.ok) throw new Error(result.error);
    document.querySelector("h1").textContent = reset ? "Password changed" : "Account created";
    document.querySelector(".muted").hidden = true;
    form.reset();
    form.hidden = true;
    document.querySelector("#recovery-code").textContent = result.recovery_code;
    document.querySelector("#recovery").hidden = false;
  } catch (error) {
    statusLine.textContent = error.message;
    button.disabled = false;
  }
};

// Prevent the Back button from displaying an old code.
window.addEventListener("pagehide", () => {
  const code = document.querySelector("#recovery-code");
  if (code) code.textContent = "";
});
window.addEventListener("pageshow", (event) => {
  if (event.persisted) location.reload();
});
