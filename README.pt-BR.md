# Aprumo

> Cópia de leitura em português do [README.md](README.md). O arquivo em inglês é a fonte da verdade; se os dois divergirem, vale o inglês.

O Aprumo é um auditor determinístico para repositórios que usam o
[GitHub Spec Kit](https://github.com/github/spec-kit). Ele confere se a spec, a lista de tarefas,
os testes e os resultados dos testes continuam alinhados, e **falha** quando eles se desalinham.
Não usa IA: o mesmo repositório sempre gera o mesmo relatório.

Linguagens auditadas: .NET (C#, com xUnit, NUnit ou MSTest) e Go. Um repositório pode ter as
duas; o Aprumo detecta todas na mesma execução e gera um único relatório.

## O que ele confere

| Regra | Achado |
|---|---|
| `requirement-without-test` | Um requisito (`FR-NNN`) ao qual nenhum teste aponta. |
| `orphan-test` | Um teste que aponta para um requisito que nenhuma spec define, ou cujo vínculo está malformado. |
| `task-done-without-passing-test` | Uma tarefa marcada como concluída que cita um requisito sem teste que passou nos últimos resultados. |

Um teste só conta como aprovado se todas as entradas de resultado dele passaram, incluindo cada
caso de um teste com vários dados, cada subteste de Go e cada arquivo de resultado que o menciona.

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

   Em Go, um teste aponta para requisitos com linhas `// Spec:` no comentário de documentação,
   uma por requisito, logo acima do `func`:

   ```go
   // TestRejectsEmptyName checks that an empty name is refused.
   // Spec: 001/FR-003
   func TestRejectsEmptyName(t *testing.T) { ... }
   ```

   Uma linha `// Spec:` em algo que não é teste (um helper, `TestMain`, um benchmark, um tipo)
   para a auditoria com exit 2. As convenções de Go estão em
   [conventions.md](specs/002-go-adapter-self-audit/contracts/conventions.md).

Os resultados de teste vêm de arquivos que a execução dos testes já gerou: TRX
(`dotnet test --logger trx`), JUnit XML ou o fluxo JSON do `go test -json`:

```sh
mkdir -p TestResults && go test -json ./... > TestResults/go-test.json
```

Sem configuração, o Aprumo lê todo arquivo `*.trx`, e todo arquivo JUnit `*.xml` e todo fluxo JSON
do Go (`*.json`) dentro de uma pasta `TestResults`. Outros arquivos XML e JSON ali são ignorados.

## Configuração (opcional)

Um `aprumo.yml` na raiz do repositório substitui os padrões. Todas as chaves são opcionais. Chave
desconhecida é erro.

```yaml
specs: specs                     # pasta com as pastas de feature do Spec Kit
exclude:                         # nunca lidos como projeto, código de teste ou resultado
  - "**/testdata"
tests:
  dotnet:
    projects:                    # globs de .csproj; dispensa a detecção de projeto de teste
      - "tests/**/*.csproj"
  go:
    projects:                    # globs de go.mod; sem isto, todo go.mod
      - "go.mod"
  results:                       # arquivos de resultado TRX, JUnit XML ou JSON do Go
    - "**/TestResults/*.trx"
```

- Cada linguagem é detectada, a menos que você defina o `projects` dela. Uma lista vazia
  (`projects: []`) desliga a linguagem; a configuração de uma linguagem nunca muda a de outra.
- O `exclude` vence qualquer outra configuração. Ele nunca vale para a pasta de specs nem para este
  arquivo.

Use `--config <file>` para apontar outro arquivo. Veja
[contracts/config.md](specs/002-go-adapter-self-audit/contracts/config.md).

### Migração da versão 1

| Versão 1 | Versão 2 |
|---|---|
| `tests.projects: [...]` | `tests.dotnet.projects: [...]` |

Um arquivo da versão 1 para com exit 2 e uma mensagem que indica a chave nova.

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

Em desenvolvimento inicial: o Aprumo cobre .NET, Go e o Spec Kit 1.5.0, e audita o próprio
repositório no CI. Quando o Aprumo
detecta outra versão do Spec Kit, ele mostra um aviso e roda mesmo assim.

## Licença

[MIT](LICENSE)
