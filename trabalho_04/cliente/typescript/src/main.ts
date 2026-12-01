import process from "node:process";

import { executarMenuInterativo } from "./cli.ts";
import { executarDemo } from "./demo.ts";
import { imprimirErro } from "./formatador.ts";
import { LojaCliente } from "./proxies.ts";

interface ConfigCLI {
  urlBase: string;
  prefixoRequestId: string;
  modoDemo: boolean;
  mostrarAjuda: boolean;
}

function interpretarArgumentos(argv: string[]): ConfigCLI {
  let urlBase = process.env.LOJA_API_URL ?? "http://localhost:8000";
  let prefixoRequestId = process.env.LOJA_CLIENT_ID ?? "cli-ts";
  let modoDemo = false;
  let mostrarAjuda = false;

  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i];
    if (arg === "--demo") {
      modoDemo = true;
    } else if (arg === "--help" || arg === "-h") {
      mostrarAjuda = true;
    } else if (arg === "--url" && i + 1 < argv.length) {
      urlBase = argv[i + 1]!;
      i += 1;
    } else if (arg?.startsWith("--url=")) {
      urlBase = arg.slice("--url=".length);
    } else if (arg === "--id" && i + 1 < argv.length) {
      prefixoRequestId = argv[i + 1]!;
      i += 1;
    } else if (arg?.startsWith("--id=")) {
      prefixoRequestId = arg.slice("--id=".length);
    } else {
      throw new Error(`Argumento não reconhecido: "${arg}". Use --help para ver as opções.`);
    }
  }

  return { urlBase, prefixoRequestId, modoDemo, mostrarAjuda };
}

function imprimirAjuda(): void {
  console.log(`
Cliente TypeScript — Loja de Roupas (Web Service REST)

Uso:
  node src/main.ts [opções]

Opções:
  --url <URL>     Endereço base do servidor (padrão: $LOJA_API_URL ou http://localhost:8000)
  --id <PREFIXO>  Prefixo enviado em X-Request-ID (padrão: cli-ts)
  --demo          Executa a demonstração automatizada dos 3 objetos distribuídos e encerra
  -h, --help      Exibe esta mensagem de ajuda
`.trim());
}

async function main(): Promise<void> {
  const config = interpretarArgumentos(process.argv.slice(2));

  if (config.mostrarAjuda) {
    imprimirAjuda();
    return;
  }

  const cliente = new LojaCliente({
    urlBase: config.urlBase,
    prefixoRequestId: config.prefixoRequestId,
  });

  if (config.modoDemo) {
    await executarDemo(cliente);
  } else {
    await executarMenuInterativo(cliente);
  }
}

main().catch((erro) => {
  imprimirErro(erro);
  process.exitCode = 1;
});
