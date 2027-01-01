// From the template; changes belong there.
//
// Keeps the gate's tools at their pinned versions. The Makefile runs it:
//
//   tools.ts install   after `pnpm install` and `uv sync`: downloads the release
//                      binaries into bin/ and records what was installed
//   tools.ts check     before every check: fails if a tool is missing or is
//                      not the pinned one, and installs nothing
//
// Exit status: 0 if every tool is as pinned; 1, with the reason on stderr, if
// not.

import { spawnSync } from "node:child_process";
import { createHash } from "node:crypto";
import {
  chmodSync,
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join, relative } from "node:path";
import { type Config, readConfig } from "./config.ts";

interface Download {
  url: string;
  /** Of the downloaded file, as the release publishes it. */
  sha256: string;
}

interface Tool {
  name: string;
  /** Says whether a project uses the tool; absent if every project does. */
  isNeeded?: (config: Config) => boolean;
  /** By platform, as Node.js names it. */
  files: Readonly<Record<string, Download>>;
}

/** A tool's download for one platform. */
export interface Binary extends Download {
  name: string;
}

// Dependabot cannot see these: bump them by hand, digests included, in the
// template.
const tools: readonly Tool[] = [
  {
    name: "shellcheck",
    files: {
      "darwin-arm64": {
        url: "https://github.com/koalaman/shellcheck/releases/download/v0.12.0/shellcheck-v0.12.0.darwin.aarch64.tar.xz",
        sha256:
          "4ea9ce683eb2a3350fb87940161b0c2c15e5d98dff3f410860401c9c9664c11a",
      },
      "darwin-x64": {
        url: "https://github.com/koalaman/shellcheck/releases/download/v0.12.0/shellcheck-v0.12.0.darwin.x86_64.tar.xz",
        sha256:
          "31b90f7479ff233e612e5a30b8120bd16194bc7453e9dfdbec40328ad791850a",
      },
      "linux-arm64": {
        url: "https://github.com/koalaman/shellcheck/releases/download/v0.12.0/shellcheck-v0.12.0.linux.aarch64.tar.xz",
        sha256:
          "ce1d8583a588c1065afc6808ee2d80746d463228323281e625300b3c5df35491",
      },
      "linux-x64": {
        url: "https://github.com/koalaman/shellcheck/releases/download/v0.12.0/shellcheck-v0.12.0.linux.x86_64.tar.xz",
        sha256:
          "28827970d4166f58329182a0593f506ea54b40e34f18414ff43392baff9dc754",
      },
    },
  },
  {
    name: "shfmt",
    files: {
      "darwin-arm64": {
        url: "https://github.com/mvdan/sh/releases/download/v3.15.0/shfmt_v3.15.0_darwin_arm64",
        sha256:
          "f47c095e05b61181986ae2043ff5025b6b7232ac194a75f519ab3f8e364653a9",
      },
      "darwin-x64": {
        url: "https://github.com/mvdan/sh/releases/download/v3.15.0/shfmt_v3.15.0_darwin_amd64",
        sha256:
          "443074cbeda9421d3733e33f2600f918f92a0e3386dfd012379a7c933f06e89d",
      },
      "linux-arm64": {
        url: "https://github.com/mvdan/sh/releases/download/v3.15.0/shfmt_v3.15.0_linux_arm64",
        sha256:
          "80d76b688845a088c186a33842ab92678de473535e8c4a52a8777d0c69bd435a",
      },
      "linux-x64": {
        url: "https://github.com/mvdan/sh/releases/download/v3.15.0/shfmt_v3.15.0_linux_amd64",
        sha256:
          "f2492d84c0608cccadabf7b1f94f0b669352f17c5d19ecac5f1418b6835f5e41",
      },
    },
  },
  {
    name: "actionlint",
    isNeeded: ({ ci }) => ci,
    files: {
      "darwin-arm64": {
        url: "https://github.com/rhysd/actionlint/releases/download/v1.7.12/actionlint_1.7.12_darwin_arm64.tar.gz",
        sha256:
          "aba9ced2dee8d27fecca3dc7feb1a7f9a52caefa1eb46f3271ea66b6e0e6953f",
      },
      "darwin-x64": {
        url: "https://github.com/rhysd/actionlint/releases/download/v1.7.12/actionlint_1.7.12_darwin_amd64.tar.gz",
        sha256:
          "5b44c3bc2255115c9b69e30efc0fecdf498fdb63c5d58e17084fd5f16324c644",
      },
      "linux-arm64": {
        url: "https://github.com/rhysd/actionlint/releases/download/v1.7.12/actionlint_1.7.12_linux_arm64.tar.gz",
        sha256:
          "325e971b6ba9bfa504672e29be93c24981eeb1c07576d730e9f7c8805afff0c6",
      },
      "linux-x64": {
        url: "https://github.com/rhysd/actionlint/releases/download/v1.7.12/actionlint_1.7.12_linux_amd64.tar.gz",
        sha256:
          "8aca8db96f1b94770f1b0d72b6dddcb1ebb8123cb3712530b08cc387b349a3d8",
      },
    },
  },
  {
    name: "zizmor",
    isNeeded: ({ ci }) => ci,
    files: {
      "darwin-arm64": {
        url: "https://github.com/zizmorcore/zizmor/releases/download/v1.33.1/zizmor-aarch64-apple-darwin.tar.gz",
        sha256:
          "68516d45723aac36e9c87c47d56e8418009fcb919c6ceb44514d85b9d0c1c011",
      },
      "darwin-x64": {
        url: "https://github.com/zizmorcore/zizmor/releases/download/v1.33.1/zizmor-x86_64-apple-darwin.tar.gz",
        sha256:
          "8b609d38243c6dd6ddd29bf93d02d886eb507383fe4735b1cde73e66e4de4f29",
      },
      "linux-arm64": {
        url: "https://github.com/zizmorcore/zizmor/releases/download/v1.33.1/zizmor-aarch64-unknown-linux-gnu.tar.gz",
        sha256:
          "aa487c792a7cbbe86e4f8dccd3b66de33b3b51813c090aaa0842d7ea08a3fc35",
      },
      "linux-x64": {
        url: "https://github.com/zizmorcore/zizmor/releases/download/v1.33.1/zizmor-x86_64-unknown-linux-gnu.tar.gz",
        sha256:
          "3e6a301c7a820a2501915f5a9de8c0486da82bdec7965f068477538a98743d43",
      },
    },
  },
  {
    name: "golangci-lint",
    isNeeded: ({ languages }) => languages.includes("go"),
    files: {
      "darwin-arm64": {
        url: "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-2.16.0-darwin-arm64.tar.gz",
        sha256:
          "8f3104e0d219eab74e020263cc3b7a19f5b8868bbf4778ccce2eaaa86bfe5bcf",
      },
      "darwin-x64": {
        url: "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-2.16.0-darwin-amd64.tar.gz",
        sha256:
          "7710ab59de86192b35ec8426689c2f872a76ee4bd9bb32d1b5250a46bcdbe073",
      },
      "linux-arm64": {
        url: "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-2.16.0-linux-arm64.tar.gz",
        sha256:
          "528fd13315d32c624407cbd1f8e0193cbb469c3911ff5c998fbc5a40091e1066",
      },
      "linux-x64": {
        url: "https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-2.16.0-linux-amd64.tar.gz",
        sha256:
          "9bb2f6f4a1d527a30f4dbf185efcb6435e86578f3bef62eb0a476467ca15e758",
      },
    },
  },
  {
    name: "sqlc",
    isNeeded: ({ postgres }) => postgres,
    files: {
      "darwin-arm64": {
        url: "https://github.com/sqlc-dev/sqlc/releases/download/v1.32.0/sqlc_1.32.0_darwin_arm64.tar.gz",
        sha256:
          "24aaddc2fc89f51d041d124b2a11941b88b66ddec31360d616b2b8112c1f2f88",
      },
      "darwin-x64": {
        url: "https://github.com/sqlc-dev/sqlc/releases/download/v1.32.0/sqlc_1.32.0_darwin_amd64.tar.gz",
        sha256:
          "55161761d83de672a0ab072073c0957747dcc17ed69d6e9f696ab2c42a93d597",
      },
      "linux-arm64": {
        url: "https://github.com/sqlc-dev/sqlc/releases/download/v1.32.0/sqlc_1.32.0_linux_arm64.tar.gz",
        sha256:
          "ee7d51e5c61fe5dc8a55d86b783c5bc4a9a9f6537c0222380221fb9c51825c5b",
      },
      "linux-x64": {
        url: "https://github.com/sqlc-dev/sqlc/releases/download/v1.32.0/sqlc_1.32.0_linux_amd64.tar.gz",
        sha256:
          "5e7d5d0b13627b92b57f742a7ffeec3bcbf55ffbd99d7df3b70db4a38546fd91",
      },
    },
  },
  {
    name: "terraform",
    isNeeded: ({ languages }) => languages.includes("terraform"),
    files: {
      "darwin-arm64": {
        url: "https://releases.hashicorp.com/terraform/1.17.3/terraform_1.17.3_darwin_arm64.zip",
        sha256:
          "1ec818694f4905a016f34daf131ea6e8a058d1c8fb031eca3b63a19d1f22d184",
      },
      "darwin-x64": {
        url: "https://releases.hashicorp.com/terraform/1.17.3/terraform_1.17.3_darwin_amd64.zip",
        sha256:
          "f5dc415ff9368b0856f3c97c90191bf4715f9f9cfcbd6e9c9926515cd1f9f2c4",
      },
      "linux-arm64": {
        url: "https://releases.hashicorp.com/terraform/1.17.3/terraform_1.17.3_linux_arm64.zip",
        sha256:
          "f776c79bfd8ab9c2ddef36a2a2c27b8b44f9cd0ab56f7e6ce1e39e5884a985db",
      },
      "linux-x64": {
        url: "https://releases.hashicorp.com/terraform/1.17.3/terraform_1.17.3_linux_amd64.zip",
        sha256:
          "c020da3e2b9e6ab1484119034bfe4233aa2b1669fc10e2455edded020ccd0510",
      },
    },
  },
];

/** Returns what a project needs on a platform. */
export function binaries(config: Config, platform: string): Binary[] {
  return tools
    .filter(({ isNeeded }) => isNeeded?.(config) ?? true)
    .map(({ name, files }) => {
      const file = files[platform];
      if (file === undefined)
        throw new Error(`no ${name} is pinned for ${platform} in tools.ts`);
      return { name, url: file.url, sha256: file.sha256 };
    });
}

const nodePins = ["package.json", "pnpm-lock.yaml", "pnpm-workspace.yaml"];

/** Returns a SHA-256 digest in hexadecimal, as releases publish it. */
export function sha256(data: string | Uint8Array): string {
  return createHash("sha256").update(data).digest("hex");
}

/** Returns each stamp file, and what it holds when its directory is as pinned. */
export function stamps(
  root: string,
  pinned: readonly Binary[],
): Record<string, string> {
  const lock = nodePins.map((file) => readFileSync(join(root, file), "utf8"));
  const uvLock = join(root, "uv.lock");
  return {
    // Only a project with Python packages has one.
    ...(existsSync(uvLock)
      ? { [join(root, ".venv/.pins")]: sha256(readFileSync(uvLock)) }
      : {}),
    [join(root, "node_modules/.pins")]: sha256(lock.join("\0")),
    [join(root, "bin/.pins")]: sha256(JSON.stringify(pinned)),
  };
}

/** Returns what is wrong with the installed tools, a line each. */
export function problems(root: string, pinned: readonly Binary[]): string[] {
  const found = pinned
    .filter(({ name }) => !existsSync(join(root, "bin", name)))
    .map(({ name }) => `bin/${name} is not installed.`);
  for (const [file, want] of Object.entries(stamps(root, pinned))) {
    if (!existsSync(file) || readFileSync(file, "utf8") !== want)
      found.push(`${relative(root, file)} does not match the pinned versions.`);
  }
  return found;
}

/** Returns the binary inside an archive, wherever it is in there. */
function unpack({ name, url }: Binary, content: Uint8Array): Uint8Array {
  const dir = mkdtempSync(join(tmpdir(), "tools-"));
  try {
    const archive = join(dir, "archive");
    writeFileSync(archive, content);
    // GNU tar cannot read a zip archive.
    const isZip = url.endsWith(".zip");
    const { status, stderr, error } = spawnSync(
      isZip ? "unzip" : "tar",
      isZip ? ["-q", archive, "-d", dir] : ["-xf", archive, "-C", dir],
      { encoding: "utf8" },
    );
    if (error) throw error;
    if (status !== 0) throw new Error(`${url}: ${stderr}`);
    const found = readdirSync(dir, { recursive: true, withFileTypes: true })
      .filter((entry) => entry.isFile() && entry.name === name)
      .map((entry) => join(entry.parentPath, entry.name));
    const [binary] = found;
    if (binary === undefined || found.length > 1)
      throw new Error(`${url}: holds ${found.length} files named ${name}`);
    return readFileSync(binary);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

/** Downloads a tool into bin/, after comparing its digest. */
export async function install(root: string, binary: Binary): Promise<void> {
  const response = await fetch(binary.url);
  if (!response.ok) throw new Error(`${binary.url}: HTTP ${response.status}`);
  let content: Uint8Array = new Uint8Array(await response.arrayBuffer());
  const got = sha256(content);
  if (got !== binary.sha256)
    throw new Error(`${binary.url}: sha256 is ${got}, not ${binary.sha256}`);

  if (/\.(tar\.\w+|zip)$/.test(binary.url)) content = unpack(binary, content);
  const target = join(root, "bin", binary.name);
  mkdirSync(join(root, "bin"), { recursive: true });
  // A new file, since macOS can kill a signed binary overwritten in place.
  rmSync(target, { force: true });
  writeFileSync(target, content);
  chmodSync(target, 0o755);
  console.log(`installed bin/${binary.name}`);
}

async function main(mode: string | undefined): Promise<void> {
  const root = process.cwd();
  const pinned = binaries(readConfig(), `${process.platform}-${process.arch}`);

  if (mode === "install") {
    if (problems(root, pinned).some((line) => line.startsWith("bin/"))) {
      // First, so that an installation that fails halfway does not count.
      rmSync(join(root, "bin/.pins"), { force: true });
      await Promise.all(pinned.map((binary) => install(root, binary)));
    }
    for (const [file, want] of Object.entries(stamps(root, pinned)))
      writeFileSync(file, want);
  } else if (mode === "check") {
    const found = problems(root, pinned);
    if (found.length > 0)
      throw new Error(`${found.join("\n")}\nThe maintainer runs: make setup`);
  } else {
    throw new Error("usage: tools.ts install|check");
  }
}

if (import.meta.main) {
  try {
    await main(process.argv[2]);
  } catch (error) {
    console.error(error instanceof Error ? error.message : error);
    // Behind a proxy, set NODE_USE_ENV_PROXY=1: "fetch failed" says too little.
    if (error instanceof Error && error.cause !== undefined)
      console.error(error.cause);
    process.exitCode = 1;
  }
}
