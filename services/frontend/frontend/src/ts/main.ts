import { MessageScroller } from "./messageScroller";

declare global {
    interface Window {
        htmx: any;
    }
}

window.htmx.config.allowNestedOobSwaps = false; // Disable nested OOB swaps
window.htmx.config.defaultSwapStyle = "outerHTML" // Disable nested OOB swaps

// window.htmx.config.historyCacheSize = 0
document.body.addEventListener('htmx:beforeSwap', function (evt: any) {
    // Allow 422 and 400 responses to swap
    // We treat these as form validation errors
    if (evt.detail.xhr.status === 422 || evt.detail.xhr.status === 400) {
        evt.detail.shouldSwap = true;
        evt.detail.isError = false;
    }
});


document.addEventListener("click", (e: MouseEvent) => {
    const target = e.target as HTMLElement | null;
    if (!target) return;

    // --- Add user ---
    if (target.closest(".add-user")) {
        const button = target.closest(".add-user") as HTMLElement;
        const userId = button.dataset.id ?? "";
        const username = button.dataset.name ?? "";
        const container = document.querySelector("#selectedUsers") as HTMLElement | null;
        if (!container) return;

        // prevent duplicates
        if (container.querySelector(`[data-id="${userId}"]`)) return;

        // mark search button as added ✅
        button.classList.add("added");
        button.classList.add("pointer-events-none"); // prevent reselect

        // create chip element
        const div = document.createElement("div");
        div.className =
            "selected-user flex items-center justify-between px-3 py-2 rounded-lg bg-blue-50 border border-blue-200 shadow-sm cursor-pointer hover:bg-blue-100 transition";
        div.dataset.id = userId;

        div.innerHTML = `
      <span class="font-medium text-blue-800">${username}</span>
      <button
        type="button"
        class="remove-user text-red-500 hover:text-red-700 transition"
        data-id="${userId}"
      >
        ✕
      </button>
      <input type="hidden" name="user_ids" value="${userId}">
    `;

        container.prepend(div);
        return;
    }

    // --- Remove user ---
    if (target.matches(".remove-user")) {
        // get the outer container holding the user chip
        const chip = target.closest(".selected-user") as HTMLElement | null;
        if (!chip) return;

        const userId = chip.dataset.id ?? "";
        chip.remove();

        // unmark search button ❌
        const correspondingBtn = document.querySelector(
            `.add-user[data-id="${userId}"]`
        ) as HTMLElement | null;

        if (correspondingBtn) {
            correspondingBtn.classList.remove("added", "pointer-events-none");
        }

        return;
    }
});



document.addEventListener("input", (e: Event) => {
    const el = e.target as HTMLElement | null;
    if (!el) return;

    if (el.tagName.toLowerCase() === "textarea" && (el as HTMLTextAreaElement).name === "content") {
        const textarea = el as HTMLTextAreaElement;

        // Reset and re-grow height
        textarea.style.height = "auto";
        textarea.style.height = `${textarea.scrollHeight}px`;

        // Toggle vertical scrolling if too tall
        if (textarea.scrollHeight > 96) {
            textarea.style.overflowY = "auto";
        } else {
            textarea.style.overflowY = "hidden";
        }
    }
});

document.addEventListener("submit", (e: Event) => {
    const form = e.target as HTMLFormElement | null;
    if (!form) return;

    const textarea = form.querySelector("textarea[name='content']") as HTMLTextAreaElement | null;
    if (!textarea) return;

    // reset the height to initial value
    textarea.style.height = "";
    textarea.style.overflowY = "hidden";
});

document.addEventListener("click", (event: MouseEvent) => {
    // All currently open member boxes
    const boxes = document.querySelectorAll<HTMLElement>(".group-info:not(.hidden)");

    boxes.forEach((box) => {
        const target = event.target as HTMLElement | null;

        // If click happened outside both the box and the info button
        const clickedInsideBox = target?.closest(".group-info");
        const clickedInfoButton = target?.closest(".info-btn");

        if (!clickedInsideBox && !clickedInfoButton) {
            box.classList.add("hidden");
        }
    });
});


// document.addEventListener("DOMContentLoaded", () => {
//     const container = document.getElementById("message-container");
//     if (!container) return;

//     const scroller = new MessageScroller(container);
//     scroller.initScroll();

//     // Simulate receiving a new message (or call this from WebSocket / HTMX event)
//     document.addEventListener("new-message", () => {
//         scroller.handleNewMessage();
//     });
// });