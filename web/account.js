const form = document.querySelector("#form");
const statusLine = document.querySelector("#status");

form.onsubmit = async (event) => {
  event.preventDefault();

  const button = form.querySelector("button");

  button.disabled = true;
  statusLine.textContent = "";

  try {
    const response = await fetch("/api/register", {
      method: "POST",
      headers: {
        "Content-Type": "application/json"
      },
      body: JSON.stringify(
        Object.fromEntries(new FormData(form))
      )
    });

    const result = await response.json();

    if (!response.ok) {
      throw new Error(result.error);
    }

    form.reset();
    statusLine.textContent = result.message;

  } catch (error) {
    statusLine.textContent = error.message;
  } finally {
    button.disabled = false;
  }
};
