// Stop hook of /feature: a turn ends only with a status line, and a finished one only with its evidence.
// A command, not a prompt hook: Claude Code drops a skill's prompt hook after the first stop it allows.
import { readFileSync } from "node:fs";

const message = JSON.parse(readFileSync(0, "utf8")).last_assistant_message ?? "";
const status = message.match(/^\W*Status:\W*(DONE|PARTIAL|BLOCKED|WAITING)\b/m)?.[1];

function keepWorking(reason) {
  console.error(reason);
  process.exit(2);
}

if (!status) {
  keepWorking(
    "No line of the message starts with `Status:`. If work on the feature remains, do the next step now instead of announcing it. " +
      "Otherwise put `Status: DONE`, `PARTIAL`, `BLOCKED` or `WAITING` on a line of its own, as step 5 of /feature defines them.",
  );
}
if ((status === "DONE" || status === "PARTIAL") && !/github\.com\/\S+\/pull\/\d+/.test(message)) {
  keepWorking(`Status: ${status} needs the link of the open pull request. Open it if there is none, then report again.`);
}
if (status === "DONE" && !/make verify/.test(message)) {
  keepWorking("Status: DONE needs the result of `make verify`. Run it if you have not, then report again.");
}
