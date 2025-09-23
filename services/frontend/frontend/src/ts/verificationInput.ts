window.htmx.onLoad(function() {

  const inputs: NodeListOf<HTMLInputElement> = document.querySelectorAll('.code-input');
  const form = document.getElementById("verification-code-input-form") as HTMLFormElement
  const hiddenInput = document.getElementById("hidden-code-input") as HTMLInputElement

  if (form == null || hiddenInput == null) {
    return
  }

  console.log("test",)
  form.addEventListener("submit", (e) => {
    const fullCode = Array.from(inputs).map(input => input.value).join('');
    hiddenInput.value = fullCode;
    console.log("sending code: ", fullCode)
  }, true)

  inputs.forEach((input, index) => {
    // Move to next input on input
    input.addEventListener('input', () => {
      if (input.value.length === 1 && index < inputs.length - 1) {
        inputs[index + 1].focus();
      }
    });

    // Handle paste and focus last filled input
    input.addEventListener('paste', (e: ClipboardEvent) => {
      e.preventDefault();
      const pasteData = e.clipboardData?.getData('text').slice(0, 6) ?? '';
      for (let i = 0; i < pasteData.length && i < inputs.length; i++) {
        inputs[i].value = pasteData[i];
      }
      if (pasteData.length > 0) {
        inputs[Math.min(pasteData.length, inputs.length) - 1].focus();
      }
    });

    // Handle backspace to go to previous input
    input.addEventListener('keydown', (e: KeyboardEvent) => {
      if (e.key === 'Backspace' && input.value === '' && index > 0) {
        inputs[index - 1].focus();
      }
    });
  });

})
