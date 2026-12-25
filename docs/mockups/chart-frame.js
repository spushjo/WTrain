// The behaviour of ChartFrame.vue (F-057), so the mockups can be tried: pointer, touch and arrow keys pick a point.
for (const frame of document.querySelectorAll(".chart-frame")) {
  const points = JSON.parse(frame.dataset.points);
  const readout = frame.querySelector(".chart-frame__readout");
  const last = points.length - 1;
  let index = last;
  const show = (i, active) => {
    index = Math.max(0, Math.min(last, i));
    const { x, y = 0, date, value } = points[index];
    frame.style.setProperty("--x", x);
    frame.style.setProperty("--y", y);
    frame.querySelector(".chart-frame__date").textContent = date;
    frame.querySelector(".chart-frame__value").textContent = value;
    // Centred on the point, but never past the edges of the chart.
    const [room, half] = [frame.clientWidth - readout.offsetWidth, readout.offsetWidth / 2];
    frame.style.setProperty("--readout", `${Math.max(0, Math.min(room, (x / 100) * frame.clientWidth - half))}px`);
    frame.setAttribute("aria-valuenow", index + 1);
    frame.setAttribute("aria-valuetext", `${date}: ${value}`);
    frame.classList.toggle("chart-frame--active", active);
    for (const mark of frame.querySelectorAll("[data-mark]"))
      mark.classList.toggle("week-bars__bar--dimmed", active && Number(mark.dataset.mark) !== index);
  };
  const point = (event) => {
    const box = frame.getBoundingClientRect();
    const at = (100 * (event.clientX - box.left)) / box.width;
    const distance = points.map(({ x }) => Math.abs(x - at));
    show(distance.indexOf(Math.min(...distance)), true);
  };
  const rest = () => show(last, false);
  frame.addEventListener("pointerdown", point);
  frame.addEventListener("pointermove", point);
  // A tap keeps its value until the next tap elsewhere; only a mouse resets by leaving.
  frame.addEventListener("pointerleave", (event) => event.pointerType === "mouse" && rest());
  frame.addEventListener("pointercancel", rest);
  frame.addEventListener("blur", rest);
  frame.addEventListener("keydown", (event) => {
    const to = { ArrowLeft: index - 1, ArrowDown: index - 1, ArrowRight: index + 1, ArrowUp: index + 1, Home: 0, End: last }[event.key];
    if (to === undefined && event.key !== "Escape") return;
    event.preventDefault();
    if (to === undefined) rest();
    else show(to, true);
  });
  // The font or the width of the page changed: place the readout again.
  const place = new ResizeObserver(() => show(index, frame.classList.contains("chart-frame--active")));
  place.observe(frame);
  place.observe(readout);
}
