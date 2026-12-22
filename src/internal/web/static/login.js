// A link preview must not consume a one-time login token.
const loginForm = document.getElementById('login-link');
loginForm.hidden = true;
function enterAccount() {
  if (document.visibilityState !== 'visible') return;
  document.removeEventListener('visibilitychange', enterAccount);
  loginForm.requestSubmit();
}
document.addEventListener('visibilitychange', enterAccount);
enterAccount();
