const copyPix = document.getElementById("copy-pix");
if (copyPix) {
  copyPix.hidden = false;
  copyPix.addEventListener("click", async () => {
    const code = document.getElementById("pix-code");
    const status = document.getElementById("copy-status");
    try {
      await navigator.clipboard.writeText(code.value);
      status.textContent = "Código copiado.";
    } catch {
      code.select();
      status.textContent = "Copie o código selecionado e cole no aplicativo do banco.";
    }
  });
}
