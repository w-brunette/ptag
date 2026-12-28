// Leave the section links and all panels visible when JavaScript is unavailable.
const tabList = document.querySelector(".tag-tabs");
if (tabList) {
  const tabs = Array.from(tabList.querySelectorAll("a"));
  const panels = tabs.map(tab => document.getElementById(tab.hash.slice(1)));
  tabList.setAttribute("role", "tablist");

  function selectTab(index) {
    tabs.forEach((tab, i) => {
      tab.setAttribute("aria-selected", String(i === index));
      tab.tabIndex = i === index ? 0 : -1;
      panels[i].hidden = i !== index;
    });
  }

  function activate(index) {
    selectTab(index);
    tabs[index].focus({preventScroll: true});
    if (location.hash !== tabs[index].hash) {
      history.pushState(null, "", tabs[index].hash);
    }
  }

  tabs.forEach((tab, i) => {
    const panel = panels[i];
    tab.id = "tab-" + panel.id;
    tab.setAttribute("role", "tab");
    tab.setAttribute("aria-controls", panel.id);
    panel.setAttribute("role", "tabpanel");
    panel.setAttribute("aria-labelledby", tab.id);
    panel.tabIndex = 0;
    tab.addEventListener("click", event => {
      if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) return;
      event.preventDefault();
      activate(i);
    });
    tab.addEventListener("keydown", event => {
      let next;
      switch (event.key) {
        case "ArrowLeft": next = (i + tabs.length - 1) % tabs.length; break;
        case "ArrowRight": next = (i + 1) % tabs.length; break;
        case "Home": next = 0; break;
        case "End": next = tabs.length - 1; break;
        case " ": next = i; break;
        default: return;
      }
      event.preventDefault();
      activate(next);
    });
  });

  function syncHash() {
    const hash = location.hash === "#atividade" ? "#historico" : location.hash;
    const index = tabs.findIndex(tab => tab.hash === hash);
    selectTab(Math.max(0, index));
    if (index >= 0) tabList.scrollIntoView({block: "nearest"});
  }
  window.addEventListener("hashchange", syncHash);
  syncHash();
}
