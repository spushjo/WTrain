import { describe, expect, it } from "vitest";
import * as kit from "./index";

// 05-ux-and-design.md, "Components and BEM blocks": the shared/ui components F-005 builds.
const kitComponents = [
  "PageHeader",
  "AppPanel",
  "AppButton",
  "AppBadge",
  "StatValue",
  "StatGrid",
  "DataTable",
  "NumberStepper",
  "SegmentedControl",
  "ActionBar",
  "VisuallyHidden",
];

describe("@/shared/ui", () => {
  it("exports every kit component of 05's first table", () => {
    const missing = kitComponents.filter((name) => !(name in kit));
    expect(missing, "kit components missing from @/shared/ui").toEqual([]);
  });
});
