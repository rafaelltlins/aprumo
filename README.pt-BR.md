# Aprumo

> Cópia de leitura em português do [README.md](README.md). O arquivo em inglês é a fonte da verdade; se os dois divergirem, vale o inglês.

O Aprumo é um auditor determinístico para repositórios que usam o
[GitHub Spec Kit](https://github.com/github/spec-kit). Ele confere se a spec, a lista de tarefas,
os testes e os resultados dos testes continuam alinhados, e **falha** quando eles se desalinham.
Não usa IA: o mesmo repositório sempre gera o mesmo relatório.

Linguagens auditadas: .NET (C#, com xUnit, NUnit ou MSTest), Go e
[JavaScript e TypeScript](#javascript-e-typescript) (com o executor do próprio Node, Vitest ou
Jest). Um repositório pode misturar todas; o Aprumo detecta cada uma na mesma execução e gera um
único relatório.

## Instalar

Baixe o Aprumo só da página oficial de versões,
<https://github.com/rafaelltlins/aprumo/releases>. Cada versão tem um arquivo `SHA256SUMS`:
conferir o download com ele detecta um arquivo corrompido ou alterado no caminho até você. Isso
não protege contra uma versão comprometida, porque o `SHA256SUMS` é publicado junto com os
arquivos.

As versões cobrem Windows, Linux e macOS em amd64 (x86-64) e arm64. Em outros sistemas,
[compile a partir do código-fonte](#compilar-a-partir-do-código-fonte). Fixe uma versão (`0.1.0`
abaixo) e use a mesma em todas as máquinas e no CI; a
[política de versões](docs/versioning.pt-BR.md) diz o que uma versão nova pode mudar.

### Numa máquina

**Linux / macOS** (`sh`; ajuste `os` e `arch`; não precisa de administrador):

```sh
version=0.1.0; os=linux; arch=amd64            # os: linux | darwin; arch: amd64 | arm64
sum="sha256sum"                                # macOS: sum="shasum -a 256"
base=https://github.com/rafaelltlins/aprumo/releases/download/v$version
dir="$HOME/.local/bin"; mkdir -p "$dir"; cd "$(mktemp -d)"
curl -fsSLO "$base/aprumo-$os-$arch" -O "$base/SHA256SUMS" &&
  $sum -c --ignore-missing SHA256SUMS &&
  chmod +x "aprumo-$os-$arch" && mv "aprumo-$os-$arch" "$dir/aprumo" &&
  echo "installed $dir/aprumo" ||
  echo "install failed: download again; if the checksum fails again, open an issue" >&2
case ":$PATH:" in *":$dir:"*) ;; *) echo "add $dir to PATH in your shell profile" ;; esac
aprumo version
```

Todos os passos estão encadeados: se um download ou a conferência falhar, nada é marcado como
executável nem movido, mesmo colando as linhas uma a uma. Para instalar para todos os usuários,
use `dir=/usr/local/bin` e `sudo mv`.

**Windows** (PowerShell 5.1 ou 7; instala para o usuário atual):

```powershell
$version = '0.1.0'; $arch = 'amd64'            # amd64 | arm64
$base = "https://github.com/rafaelltlins/aprumo/releases/download/v$version"
$file = "aprumo-windows-$arch.exe"
$dir = "$env:LOCALAPPDATA\Programs\aprumo"; New-Item -ItemType Directory -Force $dir | Out-Null
$tmp = Join-Path ([IO.Path]::GetTempPath()) ([IO.Path]::GetRandomFileName())
New-Item -ItemType Directory $tmp | Out-Null
Invoke-WebRequest "$base/$file" -OutFile "$tmp\$file" -UseBasicParsing
Invoke-WebRequest "$base/SHA256SUMS" -OutFile "$tmp\SHA256SUMS" -UseBasicParsing
$expected = (Get-Content "$tmp\SHA256SUMS" | Where-Object { $_ -match "  $([regex]::Escape($file))$" }) -replace ' .*$'
if (-not $expected -or (Get-FileHash "$tmp\$file" -Algorithm SHA256).Hash -ne $expected) {
  throw "checksum mismatch for ${file}: download it again; if it fails again, open an issue"
}
Move-Item -Force "$tmp\$file" "$dir\aprumo.exe"
# once: put the folder on your user PATH, then open a new terminal
$userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
if (($userPath -split ';') -notcontains $dir) {
  [Environment]::SetEnvironmentVariable('Path', (@($userPath, $dir) -ne '' -join ';'), 'User')
}
& "$dir\aprumo.exe" version
```

Os dois baixam para uma pasta temporária e só substituem o executável instalado depois que a
conferência passa, então uma instalação ou atualização que falha deixa a versão anterior
funcionando. Quando a conferência falha, a mensagem diz qual arquivo: baixe de novo e, se falhar
outra vez, abra uma issue. As mensagens dentro dos comandos ficam em inglês.

- **Conferir**: rode `aprumo version` num terminal novo. Se aparecer outra versão, outro
  `aprumo` vem antes no seu `PATH` (por exemplo um instalado com `go install` em `~/go/bin`).
- **Atualizar**: rode os mesmos comandos com a versão nova; o executável é substituído.
- **Remover**: apague `~/.local/bin/aprumo` (ou `/usr/local/bin/aprumo`). No Windows, apague
  `%LOCALAPPDATA%\Programs\aprumo` e tire essa pasta do `PATH` do usuário.
- **Rede bloqueada ou proxy**: baixe o executável e o `SHA256SUMS` por outro meio para uma mesma
  pasta e rode lá só a conferência:

  ```sh
  sha256sum -c --ignore-missing SHA256SUMS      # macOS: shasum -a 256 -c --ignore-missing SHA256SUMS
  ```

  No Windows, rode as linhas `$expected` e `if` acima com `$tmp` apontando para essa pasta.
  Configurar o proxy fica por sua conta.
- **macOS**: arquivos baixados com `curl` não ficam em quarentena. Um arquivo baixado pelo
  navegador pode ser bloqueado por não ser assinado; `xattr -d com.apple.quarantine aprumo`
  libera.
- **Fixe uma versão**: `…/releases/latest/download/<arquivo>` serve para experimentar o Aprumo à
  mão, mas uma versão nova pode trazer novos apontamentos; para uso real, fixe uma.
- **Ferramentas**: `sha256sum` do GNU coreutils 8.25 ou mais recente, `shasum` do macOS 12 ou
  mais recente, PowerShell 5.1 ou 7.
- **Com Go** (opcional): `go install github.com/rafaelltlins/aprumo/cmd/aprumo@v0.1.0`. Os
  executáveis baixados são o caminho suportado.

### No CI (GitHub Actions)

Estes passos instalam uma versão fixa nos runners Ubuntu e Windows do GitHub usando só
ferramentas que os runners já têm, sem Action de terceiros. Para mudar de versão, altere
`APRUMO_VERSION`; mantenha a mesma versão das máquinas dos desenvolvedores.

```yaml
env:
  APRUMO_VERSION: 0.1.0

steps:
  - name: Install Aprumo (unsupported runner)
    if: (runner.os != 'Linux' && runner.os != 'Windows') || runner.arch != 'X64'
    shell: bash
    run: |
      echo "::error::The Aprumo install steps cover Linux and Windows on x64; set the values for $RUNNER_OS $RUNNER_ARCH (see the README)"
      exit 1

  - name: Install Aprumo (Linux)
    if: runner.os == 'Linux' && runner.arch == 'X64'
    shell: bash
    run: |
      base=https://github.com/rafaelltlins/aprumo/releases/download/v$APRUMO_VERSION
      dir="$RUNNER_TEMP/aprumo" && mkdir -p "$dir" && cd "$dir"
      curl -fsSLO "$base/aprumo-linux-amd64" -O "$base/SHA256SUMS"
      sha256sum -c --ignore-missing SHA256SUMS || {
        echo "::error::checksum mismatch for aprumo-linux-amd64: re-run the job; if it fails again, open an issue"
        exit 1
      }
      mv aprumo-linux-amd64 aprumo && chmod +x aprumo
      echo "$dir" >> "$GITHUB_PATH"

  - name: Install Aprumo (Windows)
    if: runner.os == 'Windows' && runner.arch == 'X64'
    shell: pwsh
    run: |
      $base = "https://github.com/rafaelltlins/aprumo/releases/download/v$env:APRUMO_VERSION"
      $dir = Join-Path $env:RUNNER_TEMP 'aprumo'; New-Item -ItemType Directory -Force $dir | Out-Null
      $file = 'aprumo-windows-amd64.exe'
      Invoke-WebRequest "$base/$file" -OutFile "$dir\aprumo.exe"
      Invoke-WebRequest "$base/SHA256SUMS" -OutFile "$dir\SHA256SUMS"
      $expected = (Get-Content "$dir\SHA256SUMS" | Where-Object { $_ -match "  $([regex]::Escape($file))$" }) -replace ' .*$'
      if (-not $expected -or (Get-FileHash "$dir\aprumo.exe" -Algorithm SHA256).Hash -ne $expected) {
        throw "checksum mismatch for ${file}: re-run the job; if it fails again, open an issue"
      }
      Add-Content $env:GITHUB_PATH $dir

  # produce test results where Aprumo looks for them (see the configuration docs):
  #   dotnet test --logger trx            or   go test -json ./... > TestResults/go-test.json
  #   npx vitest run --reporter=junit --outputFile=TestResults/vitest.xml   (Node and Jest: see the README)
  - name: Aprumo audit
    run: aprumo audit
```

- Rode os testes antes do passo de auditoria, para os resultados estarem onde a
  [configuração](#configuração-opcional) do Aprumo os lê (por padrão, todo `*.trx`, e JUnit XML e
  JSON do Go dentro de `TestResults`).
- O passo de auditoria reprova o job com exit 1 (desalinhamento) ou 2 (não conseguiu rodar).
- Sem rede ou com o download interrompido, o passo de instalação falha (`curl -f`,
  `Invoke-WebRequest` ou a conferência), e nenhum executável utilizável fica para trás.
- **Outros runners**: em runners arm64, use `aprumo-linux-arm64` ou `aprumo-windows-arm64.exe`. Em
  runners macOS, use o passo do Linux com `aprumo-darwin-<arch>` e `shasum -a 256 -c` no lugar de
  `sha256sum -c`. Ajuste as três condições `if:`; enquanto isso, o primeiro passo falha com uma
  mensagem que diz o sistema e o processador do runner.
- **Outros sistemas de CI**: use os comandos de máquina do Linux ou do Windows num passo de
  script.
- Para guardar o relatório JSON, rode `aprumo audit --json aprumo-report.json` e envie o arquivo
  com o passo de artefato que você já usa.

### Hooks pre-push do Git

Salve um destes como `.git/hooks/pre-push`. O Git roda hooks com `sh` no Windows (Git for
Windows), no Linux e no macOS, sempre a partir da raiz do repositório, mesmo quando o push sai de
uma subpasta. Os dois precisam do `aprumo` no `PATH`.

**Rápido (recomendado no dia a dia)**: audita os resultados de teste que já estão no disco.

```sh
#!/bin/sh
# Stops the push when Aprumo finds drift. Uses the latest test results on disk;
# CI runs the full check.
exec aprumo audit
```

**Completo**: roda os testes antes, para a auditoria usar resultados novos (mais lento).

```sh
#!/bin/sh
set -e
rm -f TestResults/*.trx TestResults/*.xml TestResults/*.json   # only old result files
# .NET:
dotnet test --logger trx --results-directory TestResults
# Go:
# mkdir -p TestResults && go test -json ./... > TestResults/go-test.json
# JavaScript with Node (Vitest and Jest: see "JavaScript and TypeScript"):
# mkdir -p TestResults && node --test --test-reporter=junit --test-reporter-destination=TestResults/node.xml "tests/**/*.test.mjs"
exec aprumo audit
```

- **Para funcionar**: no Linux e no macOS, rode `chmod +x .git/hooks/pre-push`. O arquivo precisa
  ter fim de linha LF: uma linha `#!/bin/sh` terminada em CRLF falha no Linux e no macOS (o Git
  for Windows aceita, então um hook escrito no Windows pode funcionar lá e falhar em outro
  sistema). No Git Bash do Windows, `file .git/hooks/pre-push` mostra "CRLF" quando está errado, e
  `sed -i 's/\r$//' .git/hooks/pre-push` corrige.
- **Já existe um hook** (por exemplo o do Git LFS): não o substitua. Acrescente
  `aprumo audit || exit 1` (sem `exec`) no fim, antes de um `exit 0` final, se houver.
- No hook completo, um teste que falha barra o push antes da auditoria. Antes, ele apaga todo
  arquivo `.trx`, `.xml` e `.json` que esteja direto em `TestResults/`, então não guarde outros
  arquivos com essas extensões ali; subpastas e outros arquivos ficam.
- Para a auditoria ler só esses resultados novos, coloque no `aprumo.yml`:
  `tests: { results: ["TestResults/*.trx", "TestResults/*.xml", "TestResults/*.json"] }`. Com a
  configuração padrão, que lê todo `*.trx` do repositório, arquivos de resultado antigos em outras
  pastas (por exemplo a `TestResults` de um projeto de teste) ainda podem ser lidos.
- O hook rápido pode passar com resultados velhos, e o completo demora o mesmo que os seus testes.
  O CI roda a conferência completa e é a barreira que não dá para pular.
- **Pular uma vez**: `git push --no-verify` pula o hook; o CI confere mesmo assim.
- Equipes que querem hooks compartilhados podem versioná-los numa pasta e usar
  `git config core.hooksPath`.

## O que ele confere

| Regra | Achado | Padrão |
|---|---|---|
| `requirement-without-test` | Um requisito (`FR-NNN`) ao qual nenhum teste aponta. | Ligada |
| `orphan-test` | Um teste que aponta para um requisito que nenhuma spec define, ou cujo vínculo está malformado. | Ligada |
| `task-done-without-passing-test` | Uma tarefa marcada como concluída que cita um requisito sem teste que passou nos últimos resultados. | Ligada |

Regras novas saem desligadas por padrão e são ligadas na configuração, então atualizar nunca
traz apontamentos de uma regra que você não pediu (veja a
[política de versões](docs/versioning.pt-BR.md)).

Um teste só conta como aprovado se todas as entradas de resultado dele passaram, incluindo cada
caso de um teste com vários dados, cada subteste de Go e cada arquivo de resultado que o menciona.

O Aprumo só lê arquivos. Ele nunca compila, executa ou testa o seu projeto, e nunca altera um
arquivo dele. O único arquivo que ele pode gravar é o relatório JSON que você pede com `--json`.

## Compilar a partir do código-fonte

O Aprumo é um único executável, sem dependências em tempo de execução. Para compilar, é
preciso ter o [Go](https://go.dev/dl/) 1.27 ou mais recente.

```powershell
go build -o bin/aprumo.exe ./cmd/aprumo     # Windows
go build -o bin/aprumo ./cmd/aprumo         # Linux e macOS
```

Executáveis para todas as plataformas, como o processo de release os gera:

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

   JavaScript e TypeScript têm [uma seção própria](#javascript-e-typescript).

Os resultados de teste vêm de arquivos que a execução dos testes já gerou: TRX
(`dotnet test --logger trx`), JUnit XML ou o fluxo JSON do `go test -json`:

```sh
mkdir -p TestResults && go test -json ./... > TestResults/go-test.json
```

Sem configuração, o Aprumo lê todo arquivo `*.trx`, e todo arquivo JUnit `*.xml` e todo fluxo JSON
do Go (`*.json`) dentro de uma pasta `TestResults`. Outros arquivos XML e JSON ali são ignorados.

## JavaScript e TypeScript

A partir do Aprumo 0.2.0. Testes escritos com o executor do próprio Node (`node:test`, Node 20, 22,
24 e 26), Vitest 3 a 5 ou Jest 29 e 30, em arquivos `.js`, `.jsx`, `.mjs`, `.cjs`, `.ts`, `.tsx`,
`.mts` e `.cts`. Os formatos exatos estão em
[conventions.md](specs/004-javascript-adapter/contracts/conventions.md).

### Vincular um teste

Use um comentário logo acima do teste ou o requisito no título. Um dos dois basta:

```js
// Spec: 001/FR-003
test('rejects an empty name', () => {});

test('[001/FR-003] rejects an empty name', () => {});
```

- Um requisito por linha `// Spec:` ou par de colchetes; use vários para vários requisitos.
- Um teste que usa as duas formas precisa citar os mesmos requisitos nas duas; senão a auditoria
  para com exit 2.
- Um teste vinculado, e os grupos em volta dele, precisam de título fixo: texto sem `${}` nem
  marcadores como `%s`. Um título montado durante a execução para a auditoria com exit 2.
- O vínculo vai no teste, nunca num grupo (`describe`), num hook ou num subteste (`t.test`):
  exit 2.
- Depois de `Spec:`, um texto como `// Spec: see the RFC` é ignorado aqui, enquanto em .NET e Go é
  apontado. Um número ou requisito sozinho (`// Spec: 003`, `[FR-003]`) parece um vínculo
  incompleto e é apontado.
- Um teste marcado com `.todo`, `.fails`, `.failing` ou `.expectFailure` nunca prova um requisito.

**Arquivos de teste** são, por padrão, os que se chamam `*.test.<ext>` ou `*.spec.<ext>` e os que
estão numa pasta `__tests__`. Vínculos em qualquer outro arquivo são ignorados, sem aviso. Para
escolher outros arquivos, use [`tests.javascript.files`](#configuração-opcional). `node_modules`,
`bin`, `obj` e pastas que começam com `.` nunca são pesquisadas.

### Gerar os resultados

**Node** (coloque os seus arquivos de teste no fim):

```sh
mkdir -p TestResults
node --test --test-reporter=junit --test-reporter-destination=TestResults/node.xml "tests/**/*.test.mjs"
```

- O Node 20 não expande um glob entre aspas: liste os arquivos ou tire as aspas para o shell
  expandir.
- **Antes do Node 24.11.1**, o relatório não diz em que arquivo está cada teste. Um teste vinculado
  precisa então de títulos que nenhum outro arquivo repita; senão o resultado dele não é usado, e o
  achado cita o outro arquivo.
- Quando um teste tem subtestes (`t.test`), o Node relata só os subtestes. Use um `describe` em que
  os testes de dentro tenham os vínculos.

**Vitest**:

```sh
npx vitest run --reporter=junit --outputFile=TestResults/vitest.xml
```

**Jest**, com `jest-junit` 16 ou 17. As quatro opções abaixo de `outputName` são obrigatórias:

```js
// jest.config.js
module.exports = {
  reporters: ['default', ['jest-junit', {
    outputDirectory: 'TestResults', outputName: 'jest.xml',
    classNameTemplate: '{classname}', titleTemplate: '{title}',
    ancestorSeparator: ' > ', addFileAttribute: 'true',
  }]],
};
```

**TypeScript compilado antes dos testes**: compile com source maps, acrescente
`--enable-source-maps` ao comando do Node (Node 24.11.1 ou mais novo) e liste a pasta de saída (por
exemplo `dist`) em `exclude`.

Quando um resultado não é usado, o achado diz o motivo. Um teste que passou numa execução e foi
pulado em outra não fica provado; por isso, rode a auditoria onde os testes que se pulam sozinhos
(por falta de um navegador ou sistema, por exemplo) rodam de verdade.

### Começar num projeto que já existe

1. Escreva a primeira spec com o Spec Kit. Sem uma pasta `specs`, a auditoria para com exit 2.
2. Deixe os testes antigos como estão: um teste sem vínculo nunca é apontado, nem quando falha.
3. Vincule os testes da spec nova, rode-os com um dos comandos acima e rode `aprumo audit`. A
   primeira execução lista os requisitos ainda sem teste e as tarefas concluídas que nada prova.

### O que não é suportado

- Outros executores (Mocha, Jasmine, Playwright Test, Bun, Deno) e testes em `.vue` ou outros
  arquivos.
- Testes chamados por outro nome, como `const check = test; check('…')`: um vínculo `// Spec:` acima
  de um deles para a auditoria com exit 2.
- Vínculos em comentários de bloco (`/* */`) ou em funções compartilhadas que criam testes.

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
  javascript:
    files:                       # arquivos de teste JavaScript e TypeScript; substitui os nomes padrão
      - "web/tests/**/*.mjs"
  results:                       # arquivos de resultado TRX, JUnit XML ou JSON do Go
    - "**/TestResults/*.trx"
```

- Cada linguagem é detectada, a menos que você defina o `projects` dela (`files` para JavaScript e
  TypeScript, que dividem a chave `javascript`). Uma lista vazia (`projects: []`, `files: []`)
  desliga a linguagem; a configuração de uma linguagem nunca muda a de outra.
- O `exclude` vence qualquer outra configuração. Ele nunca vale para a pasta de specs nem para este
  arquivo.

Use `--config <file>` para apontar outro arquivo. Veja
[contracts/config.md](specs/002-go-adapter-self-audit/contracts/config.md) e, para a chave
`javascript`, [o acréscimo dela](specs/004-javascript-adapter/contracts/config.md).

### Migração da versão 1

| Versão 1 | Versão 2 |
|---|---|
| `tests.projects: [...]` | `tests.dotnet.projects: [...]` |

Um arquivo da versão 1 para com exit 2 e uma mensagem que indica a chave nova.

## Situação do projeto

Em desenvolvimento inicial: o Aprumo cobre .NET, Go, JavaScript, TypeScript e o Spec Kit 1.5.0, e
audita o próprio repositório no CI. Quando o Aprumo detecta outra versão do Spec Kit, ele mostra um aviso e roda mesmo assim.

## Versões e mudanças

O Aprumo segue o Versionamento Semântico. A [política de versões](docs/versioning.pt-BR.md)
define o contrato público, o que conta como mudança que quebra e como uma versão com problema é
retirada. As mudanças de cada versão estão no [CHANGELOG.md](CHANGELOG.md), em inglês.

## Segurança

Para relatar um problema de segurança, não abra uma issue pública; veja o
[SECURITY.md](SECURITY.md).

## Licença

[MIT](LICENSE)
