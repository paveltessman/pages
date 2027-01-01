const theme = document.querySelector<HTMLButtonElement>("#theme")!;
function setDark(dark: boolean) {
  document.documentElement.style.colorScheme = dark ? "dark" : "light";
  theme.textContent = dark ? "Light mode" : "Dark mode";
}
setDark(matchMedia("(prefers-color-scheme: dark)").matches);
theme.onclick = () =>
  setDark(document.documentElement.style.colorScheme !== "dark");
document
  .querySelector("#print")
  ?.addEventListener("click", () => window.print());
document.querySelector<HTMLElement>("#tools")!.hidden = false;
