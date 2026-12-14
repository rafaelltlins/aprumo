# Aprumo

> Cópia de leitura em português do [README.md](README.md). O arquivo em inglês é a fonte da verdade; se os dois divergirem, vale o inglês.

O Aprumo é um auditor determinístico para repositórios que usam o
[GitHub Spec Kit](https://github.com/github/spec-kit). Ele confere se a spec, a lista de tarefas,
os testes e os resultados dos testes continuam alinhados, e **falha** quando eles se desalinham.
Não usa IA: o mesmo repositório sempre gera o mesmo relatório.

A primeira linguagem auditada é .NET (C#, com xUnit, NUnit ou MSTest).

## O que ele confere

| Regra | Achado |
|---|---|
| `requirement-without-test` | Um requisito (`FR-NNN`) ao qual nenhum teste aponta. |
| `orphan-test` | Um teste que aponta para um requisito que nenhuma spec define, ou cujo vínculo está malformado. |
| `task-done-without-passing-test` | Uma tarefa marcada como concluída que cita um requisito sem teste que passou nos últimos resultados. |

Um teste só conta como aprovado se todas as entradas de resultado dele passaram, incluindo cada
caso de um teste com vários dados e cada arquivo de resultado que o menciona.

O Aprumo só lê arquivos. Ele nunca compila, executa ou testa o seu projeto, e nunca altera um
arquivo dele. O único arquivo que ele pode gravar é o relatório JSON que você pede com `--json`.

## Compilar

O Aprumo é um único executável, sem dependências em tempo de execução. É preciso ter o
[Go](https://go.dev/dl/) 1.27 ou mais recente.

```powershell
go build -o bin/aprumo.exe ./cmd/aprumo     # Windows
go build -o bin/aprumo ./cmd/aprumo         # Linux e macOS
```

Executáveis de distribuição para Windows, Linux e macOS (amd64 e arm64):

```powershell
pwsh scripts/build.ps1 -Version 0.1.0       # ou: scripts/build.sh 0.1.0
```

## Usar

```text
aprumo audit [--config <file>] [--json <file>] [<repository>]
aprumo version
aprumo help
```

```text
Aprumo 0.1.0 — Spec Kit 1.5.0 (detected: 1.5.0)

requirement-without-test (1)
  specs/001-sample/spec.md:9  001/FR-003  Requirement 001/FR-003 has no linked test.

orphan-test (0)

task-done-without-passing-test (1)
  specs/001-sample/tasks.md:4  001/T002  Task 001/T002 "Accept valid names in src/Name.cs" is done, but 001/FR-002 has no passing test.

Result: 2 findings (requirement-without-test: 1, orphan-test: 0, task-done-without-passing-test: 1)
```

O relatório em si é sempre em inglês.

### Códigos de saída

| Código | Significado | stdout | stderr |
|---|---|---|---|
| 0 | Auditoria concluída, nenhum achado | Relatório em texto | Vazio |
| 1 | Auditoria concluída, pelo menos um achado | Relatório em texto | Vazio |
| 2 | A auditoria não pôde terminar (entrada, configuração ou flag inválida) | Nada | `aprumo: error: …` |

Só o código de saída decide se um hook ou pipeline passa. O contrato completo está em
[contracts/cli.md](specs/001-minimal-audit-cli/contracts/cli.md).

### Relatório JSON

`--json report.json` grava também o relatório em JSON, no formato de
[report.schema.json](specs/001-minimal-audit-cli/contracts/report.schema.json). Cada achado tem
`rule`, `path`, `line`, `subject`, `related`, `description` e `message`. A `message` é para
pessoas. Para escrever um achado do seu jeito, monte o texto com os outros campos.

## Convenções

O Aprumo lê o que o Spec Kit 1.5.0 escreve, mais duas convenções pequenas. Os formatos exatos estão
em [contracts/conventions.md](specs/001-minimal-audit-cli/contracts/conventions.md).

1. **Tarefas citam requisitos** com marcações `[FR-NNN]`, da mesma feature:

   ```markdown
   - [X] T012 [P] [US1] [FR-003] Validate the name in src/App/Name.cs
   ```

   Tarefas concluídas que não citam nenhum requisito (preparação, documentação) ficam fora da
   regra de tarefas.

2. **Testes apontam para requisitos** com um atributo por requisito. O valor é
   `<chave da feature>/<ID do requisito>`, em que a chave da feature é o prefixo numérico da pasta
   da feature (`001` para `specs/001-minimal-audit-cli`):

   ```csharp
   [Fact]
   [Trait("Spec", "001/FR-003")]               // xUnit
   public void Rejects_empty_name() { }

   [Test]
   [Property("Spec", "001/FR-003")]            // NUnit
   public void Rejects_empty_name() { }

   [TestMethod]
   [TestProperty("Spec", "001/FR-003")]        // MSTest
   public void Rejects_empty_name() { }
   ```

Os resultados de teste vêm de arquivos que a execução dos testes já gerou: TRX
(`dotnet test --logger trx`) ou JUnit XML. Sem configuração, o Aprumo lê todo arquivo `*.trx` e
todo arquivo JUnit `*.xml` dentro de uma pasta `TestResults`.

## Configuração (opcional)

Um `aprumo.yml` na raiz do repositório substitui os padrões. Todas as chaves são opcionais. Chave
desconhecida é erro.

```yaml
specs: specs                     # pasta com as pastas de feature do Spec Kit
tests:
  projects:                      # globs de .csproj; dispensa a detecção de projeto de teste
    - "tests/**/*.csproj"
  results:                       # arquivos de resultado TRX ou JUnit XML
    - "**/TestResults/*.trx"
```

Use `--config <file>` para apontar outro arquivo. Veja
[contracts/config.md](specs/001-minimal-audit-cli/contracts/config.md).

## Git hook

`.git/hooks/pre-push` (no Linux e no macOS, torne-o executável):

```sh
#!/bin/sh
dotnet test --logger trx || exit 1
aprumo audit
```

O push é bloqueado quando os testes falham, quando o Aprumo encontra desalinhamento (exit 1) ou
quando a auditoria não consegue rodar (exit 2).

## CI (GitHub Actions)

```yaml
- name: Test
  run: dotnet test --logger trx
  continue-on-error: true          # deixa o Aprumo apontar quais tarefas perderam a evidência
- name: Audit
  run: aprumo audit --json aprumo-report.json
- name: Keep the report
  if: always()
  uses: actions/upload-artifact@v7
  with:
    name: aprumo-report
    path: aprumo-report.json
```

## Situação do projeto

Em desenvolvimento inicial: a primeira versão cobre .NET e o Spec Kit 1.5.0. Quando o Aprumo
detecta outra versão do Spec Kit, ele mostra um aviso e roda mesmo assim.

## Licença

[MIT](LICENSE)
