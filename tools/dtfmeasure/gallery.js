/* The DTF components WTrain's blocks follow, one labelled specimen per variant (docs/design/dtf-map.json). */
(() => {
  const D = window.DTF;
  const h = React.createElement;
  const params = new URLSearchParams(location.search);
  document.documentElement.dataset.colorMode = params.get("theme") === "dark" ? "dark" : "light";

  const round = (size, color) => ({ ratio: 1, width: size, height: size, color, rounded: true, pending: true });
  const nav = [
    { label: "Today", href: "/", icon: "home_thin", active: true },
    { label: "History", href: "/history", icon: "clock" },
    { label: "Exercises", href: "/exercises", icon: "chart" },
    { label: "Settings", href: "/settings", icon: "settings" },
  ];
  const post = (title, text, inFeed) =>
    h(D.PostCard, {
      inFeed,
      post: {
        author: { name: "Kira Volkova", href: "/u/1", avatar: round(40, "#4a7a5b"), topic: { text: "Games", href: "/g" }, time: { text: "2 hours" } },
        href: "/p/1", title, comments: "48", bookmarks: "112", views: "9.4K",
        blocks: [{ type: "text", body: [{ tag: "p", children: [text] }] }],
      },
    });
  const options = [{ value: "a", label: "All exercises" }, { value: "b", label: "Pull-up" }];
  const island = (...children) =>
    h("div", { className: "dtf-island", style: { display: "grid", gap: 12, padding: "20px var(--layout-content-offset-x)", background: "var(--theme-color-background-content)" } }, ...children);
  const title = (t) => h("div", { style: { fontSize: 20, lineHeight: "26px", fontWeight: 500 } }, t);

  const specimens = {};
  for (const type of ["primary", "secondary", "minimal", "transparent", "negative"])
    for (const size of ["s", "m", "l", "xl"]) specimens[`Button/${type}/${size}`] = () => h(D.Button, { type, size }, "Log set");
  Object.assign(specimens, {
    "Button/primary/xl/disabled": () => h(D.Button, { type: "primary", size: "xl", disabled: true }, "Log set"),
    "Button/primary/xl/loading": () => h(D.Button, { type: "primary", size: "xl", loading: true }, "Log set"),
    "Button/minimal/xl/icon": () => h(D.Button, { type: "minimal", size: "xl", icon: "plus", title: "More" }),
    "Button/minimal/xl/circle": () => h(D.Button, { type: "minimal", size: "xl", icon: "plus", title: "More", circle: true }),
    "Button/minimal/m/withicon": () => h(D.Button, { type: "minimal", size: "m", icon: "plus" }, "Add"),
    "IconButton/default": () => h(D.IconButton, { icon: "sort", title: "Sort" }),
    "IconButton/filled": () => h(D.IconButton, { icon: "dots", title: "More", look: "filled", size: 28, iconSize: 16 }),
    "RoundButton/default": () => h(D.RoundButton, { icon: "cross", title: "Close" }),
    "LinkButton/default": () => h(D.LinkButton, { href: "#a" }, "All exercises"),
    "LinkButton/small": () => h(D.LinkButton, { href: "#a", size: "small" }, "All exercises"),
    "LinkButton/tiny": () => h(D.LinkButton, { href: "#a", size: "tiny" }, "All exercises"),
    "Alert/success": () => h(D.Alert, { type: "success" }, "Set 3 saved"),
    "Alert/error": () => h(D.Alert, { type: "error" }, "2 sets couldn't be saved."),
    "Alert/warning": () => h(D.Alert, { type: "warning", action: { label: "Review" } }, "Offline"),
    "Checkbox/off": () => h(D.Checkbox, null, "Show archived"),
    "Checkbox/on": () => h(D.Checkbox, { defaultChecked: true }, "Show archived"),
    "Checkbox/invalid": () => h(D.Checkbox, { invalid: true }, "Show archived"),
    "Checkbox/disabled": () => h(D.Checkbox, { disabled: true }, "Show archived"),
    "Radio/off": () => h(D.Radio, { name: "r" }, "Metric"),
    "Radio/on": () => h(D.Radio, { name: "r", defaultChecked: true }, "Metric"),
    ...Object.fromEntries(["tiny", "small", "default", "large"].map((size) => [`Field/${size}`, () => h(D.Field, { size, defaultValue: "Pull-up" })])),
    "Field/default/invalid": () => h(D.Field, { defaultValue: "Pull-up", invalid: true, message: "Taken", messageLook: "error" }),
    "Field/default/disabled": () => h(D.Field, { defaultValue: "Pull-up", disabled: true }),
    "Field/default/hint": () => h(D.Field, { defaultValue: "Pull-up", message: "At least 12 characters" }),
    "Textarea/default": () => h(D.Textarea, { defaultValue: "Left shoulder felt fine." }),
    "Select/default": () => h(D.Select, { options, defaultValue: "a" }),
    "Tabs/default": () => h(D.Navbar, null, h(D.Tabs, { tabs: [{ label: "Popular" }, { label: "Fresh" }], active: "Popular" })),
    "Navbar/title": () => h(D.Navbar, { title: "History", right: h(D.IconButton, { icon: "sort", title: "Sort" }) }),
    "SectionHeader/default": () => h(D.SectionHeader, { title: "Topics" }),
    "Sidebar/item-active": () => h("div", { className: "dtf-sidebar-item" }, h(D.NavItem, nav[0])),
    "Sidebar/item": () => h("div", { className: "dtf-sidebar-item" }, h(D.NavItem, nav[1])),
    "NavItem/active": () => h(D.NavItem, nav[0]),
    "NavItem/default": () => h(D.NavItem, nav[1]),
    "NewsWidget/default": () => h(D.NewsWidget, { items: [{ title: "Three new bests in the last 14 days", href: "/1", comments: "63" }, { title: "Bar dip: no new best in the last 3 sessions", href: "/2", comments: "12" }, { title: "Two workouts a week", href: "/3" }] }),
    "PostCard/feed": () => h("div", { className: "dtf-posts" }, post("Friday, December 11", "Pull-up, 31 reps", "first"), post("Wednesday, December 9", "Bar dip, 45 reps", "last")),
    "PostCard/single": () => post("Ten small games for the weekend", "A short text that says what the post is about, in one or two lines."),
    "Island/title": () => island(title("Next: Bar dip"), "Text at the page's own size."),
    "PopularComments/default": () => h(D.PopularComments, { comments: [{ author: { kind: "compact", name: "Kira", avatar: round(24, "#4a7a5b") }, text: ["A short comment"], reactions: [] }], items: [] }),
    "SkeletonContent/default": () => h(D.SkeletonContent),
    "SkeletonBar/default": () => h(D.SkeletonBar, { width: 160 }),
    "TabBar/default": () => h(D.TabBar, { active: "/", items: nav.map(({ href, icon }) => ({ href, icon })) }),
    "SidebarNavigation/default": () => h("div", { style: { width: 220 } }, h(D.SidebarNavigation, { sections: [{ items: nav }] })),
    "Header/default": () => h(D.Header, {}),
    "Menu/default": () => h("div", { style: { position: "relative", height: 180 } }, h(D.PopoverMenu, { width: "240px", left: "0", top: "0", options: [{ label: "Pull-up", selected: true }, { label: "Bar dip" }, { label: "Plank", icon: "clock" }] })),
  });

  class Guard extends React.Component {
    constructor(p) { super(p); this.state = { error: null }; }
    static getDerivedStateFromError(error) { return { error }; }
    render() { return this.state.error ? h("pre", { "data-error": String(this.state.error) }, String(this.state.error)) : this.props.children; }
  }

  const root = ReactDOM.createRoot(document.getElementById("root"));
  const screen = params.get("screen");
  if (screen === "modal") {
    root.render(h(D.Modal, { title: "Choose an exercise", onClose() {} }, h("div", { style: { display: "grid", gap: 16 } }, h(D.Field, { placeholder: "Name" }), h(D.Button, { size: "xl", type: "primary" }, "Start"))));
  } else if (screen === "page") {
    root.render(h(D.Page, { tab: "/", sidebar: [{ items: nav }], popular: [], find: () => Promise.resolve([]) },
      h(D.Navbar, null, h(D.Tabs, { tabs: [{ label: "Popular" }, { label: "Fresh" }], active: "Popular" })),
      h("div", { style: { display: "grid", gap: "var(--layout-island-gap-y)", marginTop: "var(--layout-island-gap-y)" } },
        h(D.NewsWidget, { items: [{ title: "The studio showed its first trailer", href: "/1", comments: "63" }, { title: "The festival is in March", href: "/2", comments: "12" }, { title: "A second season was ordered", href: "/3", comments: "151" }] }),
        h("div", { className: "dtf-posts" }, post("Ten small games for the weekend", "A short text that says what the post is about, in one or two lines.", "first"), post("What to watch in January", "Another short text of a post in the feed.", "last")),
        island(title("Subscribe to the newsletter"), h(D.Field, { placeholder: "Email" }), h(D.Checkbox, { defaultChecked: true }, "Only the best of the week"),
          h("div", { style: { display: "flex", gap: 8 } }, h(D.Button, { size: "xl", type: "primary" }, "Subscribe"), h(D.Button, { size: "xl", type: "minimal" }, "Not now"))))));
  } else if (screen === "form") {
    root.render(h(D.Page, { tab: "/", sidebar: [{ items: nav }], popular: [], find: () => Promise.resolve([]) },
      h(D.Navbar, { title: "Bar dip", right: h(D.Button, { size: "m", type: "minimal" }, "Finish") }),
      h("div", { style: { display: "grid", gap: "var(--layout-island-gap-y)", marginTop: "var(--layout-island-gap-y)" } },
        island(h("div", null, nav.map((item) => h(D.NavItem, { key: item.label, ...item })))),
        island(title("Set 3"), h("div", { style: { display: "flex", justifyContent: "space-between", alignItems: "center" } }, h(D.Button, { size: "xl", type: "minimal", icon: "minus", title: "Fewer" }), h("span", null, "9"), h(D.Button, { size: "xl", type: "minimal", icon: "plus", title: "More" })),
          h(D.Radio, { name: "f", defaultChecked: true }, "Skip"), h(D.Radio, { name: "f" }, "1"), h(D.Field, { defaultValue: "9" })),
        island(h("div", { style: { display: "flex", gap: 8 } }, h(D.Button, { size: "xl", type: "minimal" }, "+30 s"), h(D.Button, { size: "xl", type: "minimal" }, "Skip")), h(D.Button, { size: "xl", type: "primary" }, "Log set 3")),
        h(D.Alert, { type: "warning" }, "Offline"))));
  } else {
    root.render(h("div", { style: { padding: 16, display: "grid", gap: 16, maxWidth: 640 } },
      Object.entries(specimens).map(([id, make]) =>
        h("div", { key: id, style: { minWidth: 0 } }, h("div", { style: { font: "12px/16px monospace", opacity: 0.6 } }, id), h("div", { "data-ref": id }, h(Guard, null, h(React.Fragment, null, make())))))));
  }
})();
