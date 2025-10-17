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

        eval("{__webpack_require__.r(__webpack_exports__);\n/* harmony import */ var _verificationInput__WEBPACK_IMPORTED_MODULE_0__ = __webpack_require__(/*! ./verificationInput */ \"./src/ts/verificationInput.ts\");\n/* harmony import */ var _verificationInput__WEBPACK_IMPORTED_MODULE_0___default = /*#__PURE__*/__webpack_require__.n(_verificationInput__WEBPACK_IMPORTED_MODULE_0__);\n\nwindow.htmx.config.allowNestedOobSwaps = false; // Disable nested OOB swaps\nwindow.htmx.config.defaultSwapStyle = \"outerHTML\"; // Disable nested OOB swaps\n// window.htmx.config.historyCacheSize = 0\ndocument.body.addEventListener('htmx:beforeSwap', function (evt) {\n    // Allow 422 and 400 responses to swap\n    // We treat these as form validation errors\n    if (evt.detail.xhr.status === 422 || evt.detail.xhr.status === 400) {\n        evt.detail.shouldSwap = true;\n        evt.detail.isError = false;\n    }\n});\n\n\n//# sourceURL=webpack://messaging-app/services/./src/ts/main.ts?\n}");

        /***/
      }),

/***/ "./src/ts/verificationInput.ts":
/*!*************************************!*\
  !*** ./src/ts/verificationInput.ts ***!
  \*************************************/
/***/ (() => {

        eval("{\nwindow.htmx.onLoad(function () {\n    const inputs = document.querySelectorAll('.code-input');\n    const form = document.getElementById(\"verification-code-input-form\");\n    const hiddenInput = document.getElementById(\"hidden-code-input\");\n    if (form == null || hiddenInput == null) {\n        return;\n    }\n    console.log(\"test\");\n    form.addEventListener(\"submit\", (e) => {\n        const fullCode = Array.from(inputs).map(input => input.value).join('');\n        hiddenInput.value = fullCode;\n        console.log(\"sending code: \", fullCode);\n    }, true);\n    inputs.forEach((input, index) => {\n        // Move to next input on input\n        input.addEventListener('input', () => {\n            if (input.value.length === 1 && index < inputs.length - 1) {\n                inputs[index + 1].focus();\n            }\n        });\n        // Handle paste and focus last filled input\n        input.addEventListener('paste', (e) => {\n            var _a, _b;\n            e.preventDefault();\n            const pasteData = (_b = (_a = e.clipboardData) === null || _a === void 0 ? void 0 : _a.getData('text').slice(0, 6)) !== null && _b !== void 0 ? _b : '';\n            for (let i = 0; i < pasteData.length && i < inputs.length; i++) {\n                inputs[i].value = pasteData[i];\n            }\n            if (pasteData.length > 0) {\n                inputs[Math.min(pasteData.length, inputs.length) - 1].focus();\n            }\n        });\n        // Handle backspace to go to previous input\n        input.addEventListener('keydown', (e) => {\n            if (e.key === 'Backspace' && input.value === '' && index > 0) {\n                inputs[index - 1].focus();\n            }\n        });\n    });\n});\n\n\n//# sourceURL=webpack://messaging-app/services/./src/ts/verificationInput.ts?\n}");

        /***/
      })

    /******/
  });
/************************************************************************/
/******/ 	// The module cache
/******/ 	var __webpack_module_cache__ = {};
/******/
/******/ 	// The require function
/******/ 	function __webpack_require__(moduleId) {
/******/ 		// Check if module is in cache
/******/ 		var cachedModule = __webpack_module_cache__[moduleId];
/******/ 		if (cachedModule !== undefined) {
/******/ 			return cachedModule.exports;
      /******/
    }
/******/ 		// Create a new module (and put it into the cache)
/******/ 		var module = __webpack_module_cache__[moduleId] = {
/******/ 			// no module.id needed
/******/ 			// no module.loaded needed
/******/ 			exports: {}
      /******/
    };
/******/
/******/ 		// Execute the module function
/******/ 		__webpack_modules__[moduleId](module, module.exports, __webpack_require__);
/******/
/******/ 		// Return the exports of the module
/******/ 		return module.exports;
    /******/
  }
/******/
/************************************************************************/
/******/ 	/* webpack/runtime/compat get default export */
/******/ 	(() => {
/******/ 		// getDefaultExport function for compatibility with non-harmony modules
/******/ 		__webpack_require__.n = (module) => {
/******/ 			var getter = module && module.__esModule ?
/******/ 				() => (module['default']) :
/******/ 				() => (module);
/******/ 			__webpack_require__.d(getter, { a: getter });
/******/ 			return getter;
      /******/
    };
    /******/
  })();
/******/
/******/ 	/* webpack/runtime/define property getters */
/******/ 	(() => {
/******/ 		// define getter functions for harmony exports
/******/ 		__webpack_require__.d = (exports, definition) => {
/******/ 			for (var key in definition) {
/******/ 				if (__webpack_require__.o(definition, key) && !__webpack_require__.o(exports, key)) {
/******/ 					Object.defineProperty(exports, key, { enumerable: true, get: definition[key] });
          /******/
        }
        /******/
      }
      /******/
    };
    /******/
  })();
/******/
/******/ 	/* webpack/runtime/hasOwnProperty shorthand */
/******/ 	(() => {
/******/ 		__webpack_require__.o = (obj, prop) => (Object.prototype.hasOwnProperty.call(obj, prop))
    /******/
  })();
/******/
/******/ 	/* webpack/runtime/make namespace object */
/******/ 	(() => {
/******/ 		// define __esModule on exports
/******/ 		__webpack_require__.r = (exports) => {
/******/ 			if (typeof Symbol !== 'undefined' && Symbol.toStringTag) {
/******/ 				Object.defineProperty(exports, Symbol.toStringTag, { value: 'Module' });
        /******/
      }
/******/ 			Object.defineProperty(exports, '__esModule', { value: true });
      /******/
    };
    /******/
  })();
/******/
/************************************************************************/
/******/
/******/ 	// startup
/******/ 	// Load entry module and return exports
/******/ 	// This entry module can't be inlined because the eval devtool is used.
/******/ 	var __webpack_exports__ = __webpack_require__("./src/ts/main.ts");
  /******/
  /******/
})()
  ;