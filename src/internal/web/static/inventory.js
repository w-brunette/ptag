const filters = document.querySelector("#tag-filter");
if (filters) {
  const query = filters.querySelector("input");
  const status = filters.querySelector("select");
  const normalize = text => text.toLowerCase().normalize("NFD").replace(/\p{M}/gu, "");
  const cards = Array.from(document.querySelectorAll(".tag-grid article"), card => ({
    card,
    text: normalize(card.querySelector("small").textContent + " " +
      card.querySelector("h2").textContent + " " + (card.querySelector(".loan-status")?.textContent || "")),
    states: card.dataset.status.split(" ")
  }));
  const metrics = document.querySelectorAll(".tag-metrics button");
  function filter() {
    const term = normalize(query.value.trim());
    let shown = 0;
    for (const {card, text, states} of cards) {
      card.hidden = !text.includes(term) || (status.value !== "" && !states.includes(status.value));
      if (!card.hidden) shown++;
    }
    for (const metric of metrics) {
      metric.setAttribute("aria-pressed", String(!term && metric.dataset.filter === status.value));
    }
    filters.querySelector("output").textContent = shown + " de " + cards.length;
    document.querySelector("#no-matches").hidden = shown !== 0;
  }
  filters.hidden = false;
  for (const metric of metrics) {
    metric.disabled = false;
    metric.addEventListener("click", () => {
      query.value = "";
      status.value = metric.dataset.filter;
      filter();
      status.focus({preventScroll: true});
      filters.scrollIntoView({block: "start"});
    });
  }
  filters.addEventListener("input", filter);
  window.addEventListener("pageshow", filter);
  filter();
}
