/** What both sides of the design comparison read from an element: DTF's gallery and WTrain's mockups. */
export interface ComputedLook {
  height: number;
  padding: string;
  gap: string;
  radius: string;
  color: string;
  background: string;
  border: string;
  shadow: string;
  filter: string;
  image: string;
  backdrop: string;
  type: string;
  opacity: string;
}

/** Runs in the page, so it must not use anything outside its own body. */
export function computedLook(element: Element): ComputedLook {
  const style = getComputedStyle(element);
  const box = element.getBoundingClientRect();
  const px = (value: string) => Math.round(parseFloat(value) * 100) / 100;
  // A pill written as 999px and one written as the element's height are the same shape.
  const corner = (value: string) =>
    value.includes("%")
      ? (Math.min(box.width, box.height) * parseFloat(value)) / 100
      : Math.min(px(value), Math.min(box.width, box.height) / 2);
  const side = (name: "Top" | "Right" | "Bottom" | "Left") => {
    const width = px(style[`border${name}Width`]);
    return width === 0 ? "none" : `${width}px ${style[`border${name}Color`]}`;
  };
  return {
    height: Math.round(box.height * 100) / 100,
    padding: [
      style.paddingTop,
      style.paddingRight,
      style.paddingBottom,
      style.paddingLeft,
    ]
      .map(px)
      .join(" "),
    gap: `${px(style.rowGap) || 0} ${px(style.columnGap) || 0}`,
    radius: [
      style.borderTopLeftRadius,
      style.borderTopRightRadius,
      style.borderBottomRightRadius,
      style.borderBottomLeftRadius,
    ]
      .map((value) => Math.round(corner(value) * 100) / 100)
      .join(" "),
    color: style.color,
    background: style.backgroundColor,
    border: [side("Top"), side("Right"), side("Bottom"), side("Left")].join(
      ", ",
    ),
    // Tailwind puts empty layers around a shadow; they draw nothing.
    shadow:
      style.boxShadow
        .split(/, (?=rgb)/)
        .filter((layer) => !layer.startsWith("rgba(0, 0, 0, 0)"))
        .join(", ") || "none",
    filter: style.filter,
    image: style.backgroundImage,
    backdrop: style.backdropFilter,
    type: `${px(style.fontSize)}/${px(style.lineHeight)} ${style.fontWeight}`,
    opacity: style.opacity,
  };
}
