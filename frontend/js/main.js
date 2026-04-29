// variables
let textInput = document.querySelector("#text");
let terminalInput = document.querySelectorAll("#text-content");
let cursorPointer = document.querySelector(".cursor");
let form = document.querySelector("form");
let formTarget;
let target = "#res-mobile";

// variables for modal
const modal = document.getElementById("myModal");
const modalWrap = document.querySelector("#dialog-wrap");
const closeBtn = document.getElementById("closeBtn");
let deleteBtn = document.querySelector("#deleteBtn");
let elementToDelete = null;

// Create an instance of Notyf
const notyf = new Notyf({
  duration: 1000,
  position: {
    y: "bottom",
    x: "right",
  },
  types: [
    {
      type: "success",
      background: "teal",
      dismissible: true,
    },
  ],
});

function updateTarget() {
  if (getWidth() >= 768) {
    form.setAttribute("hx-target", "#res-desktop");
    formTarget = "#res-desktop";
  } else {
    form.setAttribute("hx-target", "#res-mobile");
    formTarget = "#res-mobile";
  }

  // setting the value of target
  target = getTarget();
}

updateTarget();

// **** Event listeners ****//

// handling focus upon load
window.onload = (e) => {
  textInput.focus();
};

// listening for resize
window.addEventListener("resize", updateTarget);

// handling text input
textInput.addEventListener("input", (e) => {
  let inputVal = e.target.value;
  Array.from(terminalInput).map((terminalEl) => {
    terminalEl.innerText = inputVal;
    terminalEl.appendChild(cursorPointer);
  });

  logPos();
});

// listening to click and keyboard press
textInput.addEventListener("click", logPos);
textInput.addEventListener("keyup", logPos);

// listening for clicks on the terminal cursor
// and focusing on the inout field
Array.from(terminalInput).map((termEl) =>
  termEl.addEventListener("click", () => {
    textInput.focus();
  }),
);

// copying to clipboard
let btn = document.querySelector(target);

// adding htmx event listeners to the body
// adding event listener to the body
document.body.addEventListener("htmx:afterRequest", (e) => {
  // listening for after effect after post request
  e.target.reset();
  Array.from(terminalInput).map((terminalEl) => {
    terminalEl.innerText = "";
  });
});

// listening for error response
document.body.addEventListener("htmx:responseError", function (e) {
  notyf.error(e.detail.xhr.responseText);
});

// handling icon clicks
btn.addEventListener("click", async (e) => {
  currEl = e.target.parentElement;

  if (!currEl.classList.contains("term-disp")) {
    return;
  }

  // handling copy btn click
  if (e.target.classList.contains("fa-clone")) {
    let textToCopy = currEl.children?.[0].innerText;
    navigator.clipboard
      .writeText(textToCopy)
      .then(() => {
        // Display a success notification
        notyf.success("copied to clipboard");
      })
      .catch(() =>
        // Display an error notification
        notyf.error("Error copying to clipboard"),
      );
  }

  // handling delete btn click
  if (e.target.classList.contains("fa-trash")) {
    toggleClass(); // adding the display classes on the modal
    elementToDelete = e.target.parentElement;
  }

  // handling download
  if (e.target.classList.contains("fa-download")) {
    asciiText = currEl.children?.[0].dataset.text;
    asciiBanner = currEl.children?.[0].dataset.banner;
    await downloadFile(asciiText, asciiBanner);
  }
});

// modal open: deleting the actual element
deleteBtn.addEventListener("click", () => {
  elementToDelete.remove(); // removing the output element from DOM
  toggleClass(); // removing the display classes
});

//modal open: closing the modal in btn click
closeBtn.addEventListener("click", () => {
  toggleClass(); // removing the display classes
});

// handling click on modal wrapper body
modalWrap.addEventListener("click", () => {
  // removing the display classes
  modalWrap.classList.remove("show-flex");
  modal.classList.remove("show-flex");
});

//****  functions ****//
// getting the window width
function getWidth() {
  return window.innerWidth;
}

// getting the target from window width
function getTarget() {
  if (window.innerWidth >= 768) {
    return "#res-desktop";
  }
  return "#res-mobile";
}
// handling textarea position and content on click/key press
function logPos() {
  pos = textInput.selectionStart ?? 0;
  let rawBefore = textInput.value.slice(0, pos);
  let rawAfter = textInput.value.slice(pos);

  // Replace newlines with literal \n and escape HTML
  beforeCursor = rawBefore
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/\n/g, "\\n");
  afterCursor = rawAfter
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/\n/g, "\\n");

  // building the new element
  Array.from(terminalInput).map((terminalEl) => {
    terminalEl.innerHTML = `<span>${beforeCursor}<span class="cursor">|</span>${afterCursor}</span>`;
  });
}

// function to download file
async function downloadFile(text, banner) {
  // sending data as application/x-www-form-urlencoded
  const formData = new URLSearchParams();
  formData.append("text", text);
  formData.append("banner", banner);

  try {
    // making the request
    res = await fetch("/download", {
      method: "POST",
      body: formData,
    });

    if (!res.ok) {
      throw new Error("Download failed");
    }
    // saving the response as a blob
    blob = await res.blob();
    // making a url from the blob
    url = window.URL.createObjectURL(blob);
    // creating a link element and attaching to the document body
    a = document.createElement("a");
    a.href = url;
    document.body.appendChild(a);

    a.download = "result.txt"; // a fallback name for the download
    a.click(); // simulating a click to the element
    a.remove(); // removing the element from the DOM

    window.URL.revokeObjectURL(url); // revoking the url
  } catch (e) {
    notyf.error(e.message);
  }
}

// function to toggle flex class on elements
function toggleClass() {
  modalWrap.classList.toggle("show-flex");
  modal.classList.toggle("show-flex");
}
