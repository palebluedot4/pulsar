// From the template; changes belong there.
//
// PostToolUse: formats and checks the file Claude just wrote, and only that
// file, so a problem surfaces now rather than at the gate. Claude Code runs it
// with the pinned Node.js and passes the tool call as JSON on stdin.
//
// It runs outside the sandbox, so it must not run what a sandboxed command can
// write. The tools are those of the directory that the session started in, where
// they are read-only, also for a file in a linked worktree. They load no
// configuration that is code, and one that can name a plugin comes only from the
// root of that directory, where it is read-only. What it names is not, if that is
// another file of the project: a plugin, or a configuration that it extends.
//
// Exit status: 0 if the file is clean, or is not one to check; 2, with the
// reason on stderr, which Claude is shown, if it is not. Any other failure
// blocks too, through onFailure in .claude/settings.json.

import { spawnSync } from "node:child_process";
import { existsSync, readFileSync, realpathSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { get, readConfig } from "../../scripts/harness/config.ts";

const started = realpathSync(
  process.env.CLAUDE_PROJECT_DIR ?? fail("CLAUDE_PROJECT_DIR is not set."),
);

const prettierConfig = join(started, ".prettierrc.yaml");
const oxlintConfig = join(started, ".oxlintrc.json");

const prettier = [
  "node_modules/.bin/prettier",
  "--write",
  "--log-level=warn",
  `--config=${prettierConfig}`,
];
const markdownlint = [
  "node_modules/.bin/markdownlint-cli2",
  "--no-globs",
  "--no-modules",
];
const oxlint = [
  "node_modules/.bin/oxlint",
  `--config=${oxlintConfig}`,
  "--disable-nested-config",
  "--no-error-on-unmatched-pattern",
];
// Unlike `make fmt`, neither of these removes an unused import: an edit that
// adds an import before the edit that uses it would lose it.
const gofmt = ["bin/golangci-lint", "fmt", "--no-config", "--enable=gofmt"];
const ruffFix = [
  ".venv/bin/ruff",
  "check",
  "--fix-only",
  "--unfixable=F401",
  "--force-exclude",
  "--quiet",
];
const ruffFormat = [".venv/bin/ruff", "format", "--force-exclude", "--quiet"];

const terraform = ["bin/terraform", "fmt", "-list=false"];

interface Kind {
  /** Matched against the path from the project's root. */
  pattern: RegExp;
  /** Each a path from the root, and its arguments. */
  tools: readonly string[][];
  /** The language whose tools these are; absent if every project has them. */
  language?: string;
}

// The first one that matches decides.
const kinds: readonly Kind[] = [
  // What a skill's eval starts from, which can be wrong on purpose.
  { pattern: /^\.claude\/skills\/[^/]+\/evals\/[^/]+\/files\//, tools: [] },
  { pattern: /^\.claude\/skills\/.*\.md$/, tools: [prettier] },
  { pattern: /\.md$/, tools: [prettier, [...markdownlint, "--fix"]] },
  {
    pattern: /\.(ts|tsx|js|mjs)$/,
    tools: [prettier, oxlint],
    language: "typescript",
  },
  {
    pattern: /\.(ts|tsx|js|mjs|css|html|json|jsonc|yml|yaml)$/,
    tools: [prettier],
  },
  { pattern: /\.go$/, tools: [gofmt], language: "go" },
  {
    pattern: /\.(tf|tfvars|tftest\.hcl)$/,
    tools: [terraform],
    language: "terraform",
  },
  { pattern: /\.pyi?$/, tools: [ruffFix, ruffFormat], language: "python" },
  {
    pattern: /\.sh$|^\.githooks\//,
    tools: [["bin/shfmt", "-w"], ["bin/shellcheck"]],
  },
];

function fail(reason: string): never {
  console.error(reason);
  process.exit(2);
}

/** Returns the edited file that the hook's input names. */
function editedFile(input: string): string {
  try {
    const file = get(get(JSON.parse(input), "tool_input"), "file_path");
    if (typeof file === "string") return file;
  } catch {
    // Reported below, like input that names no file.
  }
  return fail("The format hook cannot read which file was edited.");
}

/**
 * Runs git without the programs that a repository's configuration can name for
 * these commands: one watches files, and others fetch an object that is missing. An
 * empty list of protocols allows no fetch, whatever the configuration says.
 */
function git(directory: string, ...args: readonly string[]) {
  return spawnSync("git", ["-c", "core.fsmonitor=false", ...args], {
    cwd: directory,
    encoding: "utf8",
    env: { ...process.env, GIT_ALLOW_PROTOCOL: "" },
  });
}

/**
 * Returns the git directory that all worktrees of a repository share, and the
 * root of the one that a directory is in. Outside a repository both are empty.
 */
function worktree(directory: string): [shared: string, root: string] {
  const { stdout } = git(
    directory,
    "rev-parse",
    "--path-format=absolute",
    "--git-common-dir",
    "--show-toplevel",
  );
  const [shared = "", root = ""] = stdout.split("\n");
  return [shared, root];
}

const edited = editedFile(readFileSync(0, "utf8"));
if (!existsSync(edited)) process.exit(0);
// The real path, so neither ".." nor a symlink leads out of the project. Prettier
// refuses a symlink, such as a CLAUDE.md that is AGENTS.md.
const file = realpathSync(edited);
// CLAUDE_PROJECT_DIR stays where the session started when Claude, or a subagent,
// works in a linked worktree of this project.
const [shared, root] = worktree(dirname(file));
const project =
  shared !== "" && shared === worktree(started)[0] ? root : started;
process.chdir(project);
const path = relative(project, file);
if (path.startsWith("..")) process.exit(0);
// 0 means git ignores the file, 1 that it does not.
if (git(project, "check-ignore", "-q", "--", file).status === 0)
  process.exit(0);

const { languages } = readConfig();
const kind = kinds.find(
  ({ pattern, language }) =>
    pattern.test(path) &&
    (language === undefined || languages.includes(language)),
);
for (const [command = "", ...args] of kind?.tools ?? []) {
  // In a linked worktree, oxlint would take its helper for types from there, and
  // match the paths in the configuration from the wrong root. The gate lints it.
  if (command === oxlint[0] && project !== started) continue;
  const tool = join(started, command);
  if (!existsSync(tool))
    fail(`${command} is not installed; the maintainer runs: make setup`);
  // The tools report a missing one as if they had crashed.
  for (const config of [prettierConfig, oxlintConfig])
    if (args.includes(`--config=${config}`) && !existsSync(config))
      fail(`${config} is missing. Restore it: this hook reads no other.`);
  const { status, stdout, stderr } = spawnSync(tool, [...args, file], {
    encoding: "utf8",
  });
  if (status !== 0)
    fail(`${command} reported problems in ${path}:\n${stdout}${stderr}`);
}
