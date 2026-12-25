// How the app will behave (F-057), so the mockups can be tried. Nothing here is shipped.

// Charts: a mouse, a finger or the arrow keys pick a point; at rest the last one shows (05, "Charts").
for (const chart of document.querySelectorAll(".chart")) {
  const points = JSON.parse(chart.dataset.points);
  const readout = chart.querySelector(".chart__readout");
  const plot = chart.querySelector(".chart__plot");
  const last = points.length - 1;
  let index = last;
  const show = (i, active) => {
    index = Math.max(0, Math.min(last, i));
    const { x, y, date, value } = points[index];
    chart.style.setProperty("--x", x);
    chart.style.setProperty("--y", y);
    chart.querySelector(".chart__date").textContent = date;
    chart.querySelector(".chart__value").textContent = value;
    // Centred on the point, but never past the edges of the chart.
    const [room, half] = [chart.clientWidth - readout.offsetWidth, readout.offsetWidth / 2];
    chart.style.setProperty("--readout", `${Math.max(0, Math.min(room, (x / 100) * plot.clientWidth - half))}px`);
    chart.setAttribute("aria-valuenow", index + 1);
    chart.setAttribute("aria-valuetext", `${date}: ${value}`);
    chart.classList.toggle("chart--active", active);
  };
  const pick = (event) => {
    const box = plot.getBoundingClientRect();
    const at = (100 * (event.clientX - box.left)) / box.width;
    const distance = points.map(({ x }) => Math.abs(x - at));
    show(distance.indexOf(Math.min(...distance)), true);
  };
  const rest = () => show(last, false);
  chart.addEventListener("pointerdown", pick);
  chart.addEventListener("pointermove", pick);
  // A tap keeps its value until the next tap elsewhere; only a mouse resets by leaving.
  chart.addEventListener("pointerleave", (event) => event.pointerType === "mouse" && rest());
  chart.addEventListener("pointercancel", rest);
  chart.addEventListener("blur", rest);
  chart.addEventListener("keydown", (event) => {
    const to = { ArrowLeft: index - 1, ArrowDown: index - 1, ArrowRight: index + 1, ArrowUp: index + 1, Home: 0, End: last }[event.key];
    if (to === undefined && event.key !== "Escape") return;
    event.preventDefault();
    if (to === undefined) rest();
    else show(to, true);
  });
  // The font or the width of the page changed: place the readout again.
  const place = new ResizeObserver(() => show(index, chart.classList.contains("chart--active")));
  place.observe(chart);
  place.observe(readout);
}

// The tab bar and the tapped icon bounce.
for (const item of document.querySelectorAll('.nav-bar__item[href="#"]'))
  item.addEventListener("click", (event) => {
    event.preventDefault();
    document.querySelector(".nav-bar__item--active")?.classList.remove("nav-bar__item--active");
    item.classList.add("nav-bar__item--active", "nav-bar__item--tapped");
    item.parentElement.classList.add("nav-bar__bar--tapped");
  });
document.addEventListener("animationend", ({ target }) => {
  target.closest(".nav-bar__item")?.classList.remove("nav-bar__item--tapped");
  target.classList.remove("nav-bar__bar--tapped");
});

// A chosen option takes the tick.
for (const option of document.querySelectorAll(".segmented__option"))
  option.addEventListener("click", () => {
    const old = option.parentElement.querySelector(".segmented__option--selected");
    if (old === option) return;
    option.prepend(old.querySelector(".segmented__tick"));
    for (const [button, on] of [[old, false], [option, true]]) {
      button.classList.toggle("segmented__option--selected", on);
      button.setAttribute("aria-checked", on);
    }
  });
