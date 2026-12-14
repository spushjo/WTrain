import { dirname } from "node:path";

// Go files sit outside frontend/, which only a pattern starting with ../ can match.
// gofumpt -l exits 0 when it would reformat; -d exits 1, so the hook fails.
const gofumpt = "go run mvdan.cc/gofumpt@v0.12.0 -d";

export default {
  "*.{ts,vue}": ["prettier --write", "eslint --fix"],
  "*.{css,vue}": "stylelint",
  "../**/*.go": (files) => [
    `${gofumpt} ${files.join(" ")}`,
    `go vet ${[...new Set(files.map(dirname))].join(" ")}`,
  ],
};
