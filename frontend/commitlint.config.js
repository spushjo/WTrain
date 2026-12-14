// Types and scopes of 08-git-and-ci.md, "Commits".
export default {
  extends: ["@commitlint/config-conventional"],
  rules: {
    "type-enum": [
      2,
      "always",
      [
        "feat",
        "fix",
        "perf",
        "refactor",
        "test",
        "docs",
        "build",
        "ci",
        "chore",
        "revert",
      ],
    ],
    "scope-enum": [
      2,
      "always",
      [
        "api",
        "auth",
        "analytics",
        "export",
        "log",
        "ui",
        "db",
        "install",
        "release",
        "spec",
        "deps",
      ],
    ],
    "header-max-length": [2, "always", 72],
    "body-max-line-length": [2, "always", 72],
  },
};
