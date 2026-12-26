const filters = document.querySelector("#tag-filter");
if (filters) {
  const query = filters.querySelector("input");
  const status = filters.querySelector("select");
  const model = filters.querySelector('[name="tipo"]');
  const normalize = text => text.toLowerCase().normalize("NFD").replace(/\p{M}/gu, "");
  const cards = Array.from(document.querySelectorAll(".tag-grid article"), card => ({
    card,
    text: normalize(card.querySelector("small").textContent + " " +
      card.querySelector("h2").textContent + " " + (card.querySelector(".loan-status")?.textContent || "")),
    states: card.dataset.status.split(" ")
  }));
  function filter() {
    const term = normalize(query.value.trim());
    let shown = 0;
    for (const {card, text, states} of cards) {
      card.hidden = (model?.value && model.value !== card.dataset.model) || !text.includes(term) || (status.value !== "" && !states.includes(status.value));
      if (!card.hidden) shown++;
    }
    filters.querySelector("output").textContent = shown + " de " + cards.length;
    document.querySelector("#no-matches").hidden = shown !== 0;
  }
  filters.hidden = false;
  if (location.pathname === "/minhas/tags") {
    filters.addEventListener("change", () => {
      const url = new URL(location.href);
      if (status.value) url.searchParams.set("situacao", status.value);
      else url.searchParams.delete("situacao");
      if (model?.value) url.searchParams.set("tipo", model.value);
      else url.searchParams.delete("tipo");
      history.replaceState(history.state, "", url);
    });
  }
  filters.addEventListener("input", filter);
  window.addEventListener("pageshow", filter);
  filter();
}
