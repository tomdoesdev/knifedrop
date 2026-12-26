// The card builder's page. It starts the Go half, which knows the rules, and passes questions
// on to it. Run it with: mise run cards
import { existsSync } from "node:fs";
import { join } from "node:path";
import index from "./index.html";

const project = join(import.meta.dir, "../../..");
const pictures = join(project, "assets/look");
const port = Number(process.env.PORT ?? 4180);

const rules = startRules();
const server = startServer();
console.log(`The card builder is at ${server.url}\nPress Ctrl+C to stop it.`);

function startServer() {
  try {
    return Bun.serve({
      hostname: "127.0.0.1", // nobody else on your network can reach it
      port,
      development: true, // changes to the page show up straight away
      routes: {
        "/": index,
        "/ask": { POST: answer },
        "/look.json": () => new Response(Bun.file(join(pictures, "look.json"))),
        "/pictures/:kind/:name": picture,
      },
      fetch: () => new Response("There's nothing here.", { status: 404 }),
    });
  } catch (error) {
    if (error.code !== "EADDRINUSE") throw error;
    console.error(`Something is already using port ${port}. It may be another card builder. To use a different one, run: PORT=4181 mise run cards`);
    process.exit(1);
  }
}

// Other websites can send things to a server on your computer. This can change your files, so
// it only listens to its own page.
function fromOurPage(request) {
  const ours = [`127.0.0.1:${port}`, `localhost:${port}`];
  const origin = request.headers.get("origin");
  return ours.includes(request.headers.get("host")) && ours.some((host) => origin === `http://${host}`);
}

async function answer(request) {
  if (!fromOurPage(request)) return new Response("Only the card builder's page can ask.", { status: 403 });
  return Response.json(await rules.ask(await request.json()));
}

function picture({ params: { kind, name } }) {
  const file = join(pictures, kind, `${name}.png`);
  const safe = ["cards", "coins", "symbols"].includes(kind) && /^[a-z0-9_]+$/.test(name);
  if (safe && existsSync(file)) return new Response(Bun.file(file));
  if (safe && kind === "cards") return new Response(Bun.file(join(pictures, "no-picture.png")));
  return new Response("There's no such picture.", { status: 404 });
}

// startRules runs the Go half. It stops by itself when this does.
function startRules() {
  const go = Bun.spawn(["go", "run", "./cmd/cards"], { cwd: project, stdin: "pipe", stdout: "pipe", stderr: "inherit" });
  const waiting = new Map();
  let last = 0;
  listen(go.stdout, waiting);
  go.exited.then(() => {
    console.error("The part that knows the rules has stopped, so the card builder has to stop too.");
    process.exit(1);
  });
  return {
    ask(question) {
      const num = ++last;
      const { promise, resolve } = Promise.withResolvers();
      waiting.set(num, resolve);
      go.stdin.write(`${JSON.stringify({ ...question, num })}\n`);
      go.stdin.flush();
      return promise;
    },
  };
}

async function listen(stream, waiting) {
  const decoder = new TextDecoder();
  let rest = "";
  for await (const bytes of stream) {
    const lines = (rest + decoder.decode(bytes, { stream: true })).split("\n");
    rest = lines.pop();
    for (const line of lines) {
      const { num, ...result } = JSON.parse(line);
      waiting.get(num)?.(result);
      waiting.delete(num);
    }
  }
}
