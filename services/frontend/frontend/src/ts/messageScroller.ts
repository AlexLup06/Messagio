/**
 * messageScroller
 * ----------------
 * Handles scrolling logic for a chat message container:
 * - Scrolls to "New Messages" divider if it exists (centered)
 * - Otherwise scrolls to bottom on load
 * - Keeps scroll position stable unless user is near bottom
 * - Can auto-scroll when new messages arrive
 */

export class MessageScroller {
    private container: HTMLElement;
    private userIsAtBottom = true;

    constructor(container: HTMLElement) {
        this.container = container;
        this.observeScroll();
    }


    /** Call once on page load or when messages render */
    initScroll(): void {
        const marker = this.container.querySelector<HTMLElement>("#new-messages-marker");

        if (marker) {
            // Scroll so the "New Messages" marker is roughly in the middle
            const offset = marker.offsetTop - this.container.clientHeight / 2;
            this.container.scrollTo({
                top: Math.max(offset, 0),
                behavior: "auto",
            });
        } else {
            // No unread marker → scroll to bottom
            this.container.scrollTop = this.container.scrollHeight;
        }
    }

    /** Observe user scroll to detect when they’re near the bottom */
    private observeScroll(): void {
        this.container.addEventListener("scroll", () => {
            const nearBottom =
                this.container.scrollHeight - this.container.scrollTop - this.container.clientHeight < 100;
            this.userIsAtBottom = nearBottom;
        });
    }

    /** Called when new messages arrive */
    handleNewMessage(): void {
        if (this.userIsAtBottom) {
            this.container.scrollTo({
                top: this.container.scrollHeight,
                behavior: "smooth",
            });
        }
        // if not at bottom, stay in place
    }
}
