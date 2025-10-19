/*
 * ATTENTION: The "eval" devtool has been used (maybe by default in mode: "development").
 * This devtool is neither made for production nor for readable output files.
 * It uses "eval()" calls to create a separate source file in the browser devtools.
 * If you are trying to read the output file, select a different devtool (https://webpack.js.org/configuration/devtool/)
 * or disable the default devtool with "devtool: false".
 * If you are looking for production-ready output files, see mode: "production" (https://webpack.js.org/configuration/mode/).
 */
/******/ (() => { // webpackBootstrap
/******/ 	"use strict";
/******/ 	var __webpack_modules__ = ({

/***/ "./src/ts/main.ts":
/*!************************!*\
  !*** ./src/ts/main.ts ***!
  \************************/
/***/ ((__unused_webpack_module, __webpack_exports__, __webpack_require__) => {

eval("{__webpack_require__.r(__webpack_exports__);\nwindow.htmx.config.allowNestedOobSwaps = false; // Disable nested OOB swaps\nwindow.htmx.config.defaultSwapStyle = \"outerHTML\"; // Disable nested OOB swaps\n// window.htmx.config.historyCacheSize = 0\ndocument.body.addEventListener('htmx:beforeSwap', function (evt) {\n    // Allow 422 and 400 responses to swap\n    // We treat these as form validation errors\n    if (evt.detail.xhr.status === 422 || evt.detail.xhr.status === 400) {\n        evt.detail.shouldSwap = true;\n        evt.detail.isError = false;\n    }\n});\ndocument.addEventListener(\"click\", (e) => {\n    var _a, _b, _c;\n    const target = e.target;\n    if (!target)\n        return;\n    // --- Add user ---\n    if (target.closest(\".add-user\")) {\n        const button = target.closest(\".add-user\");\n        const userId = (_a = button.dataset.id) !== null && _a !== void 0 ? _a : \"\";\n        const username = (_b = button.dataset.name) !== null && _b !== void 0 ? _b : \"\";\n        const container = document.querySelector(\"#selectedUsers\");\n        if (!container)\n            return;\n        // prevent duplicates\n        if (container.querySelector(`[data-id=\"${userId}\"]`))\n            return;\n        // mark search button as added ✅\n        button.classList.add(\"added\");\n        button.classList.add(\"pointer-events-none\"); // prevent reselect\n        // create chip element\n        const div = document.createElement(\"div\");\n        div.className =\n            \"selected-user flex items-center justify-between px-3 py-2 rounded-lg bg-blue-50 border border-blue-200 shadow-sm cursor-pointer hover:bg-blue-100 transition\";\n        div.dataset.id = userId;\n        div.innerHTML = `\n      <span class=\"font-medium text-blue-800\">${username}</span>\n      <button\n        type=\"button\"\n        class=\"remove-user text-red-500 hover:text-red-700 transition\"\n        data-id=\"${userId}\"\n      >\n        ✕\n      </button>\n      <input type=\"hidden\" name=\"user_ids\" value=\"${userId}\">\n    `;\n        container.prepend(div);\n        return;\n    }\n    // --- Remove user ---\n    if (target.matches(\".remove-user\")) {\n        // get the outer container holding the user chip\n        const chip = target.closest(\".selected-user\");\n        if (!chip)\n            return;\n        const userId = (_c = chip.dataset.id) !== null && _c !== void 0 ? _c : \"\";\n        chip.remove();\n        // unmark search button ❌\n        const correspondingBtn = document.querySelector(`.add-user[data-id=\"${userId}\"]`);\n        if (correspondingBtn) {\n            correspondingBtn.classList.remove(\"added\", \"pointer-events-none\");\n        }\n        return;\n    }\n});\ndocument.addEventListener(\"input\", (e) => {\n    const el = e.target;\n    if (!el)\n        return;\n    if (el.tagName.toLowerCase() === \"textarea\" && el.name === \"content\") {\n        const textarea = el;\n        // Reset and re-grow height\n        textarea.style.height = \"auto\";\n        textarea.style.height = `${textarea.scrollHeight}px`;\n        // Toggle vertical scrolling if too tall\n        if (textarea.scrollHeight > 96) {\n            textarea.style.overflowY = \"auto\";\n        }\n        else {\n            textarea.style.overflowY = \"hidden\";\n        }\n    }\n});\ndocument.addEventListener(\"submit\", (e) => {\n    const form = e.target;\n    if (!form)\n        return;\n    const textarea = form.querySelector(\"textarea[name='content']\");\n    if (!textarea)\n        return;\n    // reset the height to initial value\n    textarea.style.height = \"\";\n    textarea.style.overflowY = \"hidden\";\n});\ndocument.addEventListener(\"click\", (event) => {\n    // All currently open member boxes\n    const boxes = document.querySelectorAll(\".group-info:not(.hidden)\");\n    boxes.forEach((box) => {\n        const target = event.target;\n        // If click happened outside both the box and the info button\n        const clickedInsideBox = target === null || target === void 0 ? void 0 : target.closest(\".group-info\");\n        const clickedInfoButton = target === null || target === void 0 ? void 0 : target.closest(\".info-btn\");\n        if (!clickedInsideBox && !clickedInfoButton) {\n            box.classList.add(\"hidden\");\n        }\n    });\n});\n\n// document.addEventListener(\"DOMContentLoaded\", () => {\n//     const container = document.getElementById(\"message-container\");\n//     if (!container) return;\n//     const scroller = new MessageScroller(container);\n//     scroller.initScroll();\n//     // Simulate receiving a new message (or call this from WebSocket / HTMX event)\n//     document.addEventListener(\"new-message\", () => {\n//         scroller.handleNewMessage();\n//     });\n// });\n\n\n//# sourceURL=webpack://messaging-app/./src/ts/main.ts?\n}");

/***/ })

/******/ 	});
/************************************************************************/
/******/ 	// The require scope
/******/ 	var __webpack_require__ = {};
/******/ 	
/************************************************************************/
/******/ 	/* webpack/runtime/make namespace object */
/******/ 	(() => {
/******/ 		// define __esModule on exports
/******/ 		__webpack_require__.r = (exports) => {
/******/ 			if(typeof Symbol !== 'undefined' && Symbol.toStringTag) {
/******/ 				Object.defineProperty(exports, Symbol.toStringTag, { value: 'Module' });
/******/ 			}
/******/ 			Object.defineProperty(exports, '__esModule', { value: true });
/******/ 		};
/******/ 	})();
/******/ 	
/************************************************************************/
/******/ 	
/******/ 	// startup
/******/ 	// Load entry module and return exports
/******/ 	// This entry module can't be inlined because the eval devtool is used.
/******/ 	var __webpack_exports__ = {};
/******/ 	__webpack_modules__["./src/ts/main.ts"](0, __webpack_exports__, __webpack_require__);
/******/ 	
/******/ })()
;