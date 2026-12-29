# Aprumo — Roteiro

> Cópia de leitura em português do [roadmap.md](roadmap.md). O arquivo em inglês é a fonte da verdade; se os dois divergirem, vale o inglês.
> Insumo para specs futuras. Nada aqui está decidido até uma spec dizer. Última revisão: 2026-12-29.

## Decisões que orientam

- **Determinístico, sempre.** O Aprumo consegue saber *quando* um arquivo mudou e *o que aponta
  para o quê*. Ele não consegue saber se uma mudança alterou o *significado*; isso exige
  julgamento (IA), que o Aprumo nunca usa. Onde uma verificação determinística é possível, nós a
  construímos; onde não é, dizemos isso.
- **Validar o núcleo em projetos reais.** O primeiro uso real é um projeto JavaScript que já existe
  e já tem muitos testes; por isso JavaScript/TypeScript é o adaptador depois do Go. O **Refinei**
  vem mais tarde, como o projeto feito do zero com o Aprumo, e é o primeiro usuário .NET real. Nos
  dois, rodar uma feature com o Aprumo no hook do Git e no CI, e transformar cada surpresa num issue.
- **Adaptadores sob demanda.** A convenção de vínculo de cada adaptador vira contrato público. Criar
  um quando um projeto real precisar, não antes.
- **Avisos que as pessoas podem reconhecer.** Regras baseadas no histórico (abaixo) geram ruído por
  natureza. Elas precisam de um jeito explícito de dizer "revisei, a spec continua certa" (por
  exemplo uma linha no commit ou uma marcação), ou as equipes vão desligá-las.

## Próximas specs, na ordem sugerida

1. **Distribuição**: binários de release (Windows, Linux, macOS; amd64 e arm64) publicados no
   GitHub, para um job de CI baixar o Aprumo sem compilar. Necessário antes do CI do Refinei.
   Feito na spec 003 (`specs/003-release-distribution`), valendo a partir da primeira versão
   estável.
2. **Extensão do Spec Kit** (`spec-kit-aprumo`, comandos `/speckit.aprumo.*`): uma camada fina sobre
   a CLI — um comando de auditoria, ganchos depois do `/speckit-tasks` e do `/speckit-implement`,
   um modelo de CI. O bloqueio de verdade continua no hook do Git e no CI (código de saída). Ver
   [discovery-notes.pt-BR.md](discovery-notes.pt-BR.md) §1–§2.
3. **Action de instalação** (a qualquer momento após a distribuição): uma GitHub Action
   (`uses: rafaelltlins/aprumo@vX.Y.Z`) que instala uma versão fixada e conferida do Aprumo. Até
   lá, o passo copiável de CI do README, da spec 003, é o caminho. Sistemas de CI que não são o
   GitHub Actions (por exemplo Azure Pipelines) usam os comandos de máquina do README num passo de
   script; um passo pronto para eles espera até um projeto precisar.
4. **Adaptador JavaScript/TypeScript**: spec 004 (`specs/004-javascript-adapter`), feito antes da
   extensão e da action porque o primeiro projeto real precisa dele. Vale a partir da versão 0.2.0.
5. **Primeiro uso real num projeto JavaScript que já existe** (não é spec do Aprumo) e depois no
   **Refinei**: os issues encontrados lá guiam as correções.
6. **Regras novas** (abaixo), escolhidas pelo que esses projetos mostrarem que falta.
7. **Outros adaptadores de linguagem** (abaixo), quando um projeto precisar.

## Regras futuras

Da lista de descoberta ([discovery-notes.pt-BR.md](discovery-notes.pt-BR.md) §3) e da conversa depois.

| Regra | O que pega | Como (determinístico) | Ruído | Ordem |
|---|---|---|---|---|
| **Teste sem vínculo** | Um teste sem vínculo `Spec`: comportamento testado mas não especificado | Os adaptadores já acham os testes; reportar os que não têm vínculo | Baixo | 1ª |
| **Spec alterada depois dos testes** | O texto de um requisito mudou num commit posterior à última mudança nos testes ligados a ele | Histórico do Git da linha do requisito comparado ao das funções de teste ligadas | Médio | 2ª |
| **Arquivo sem tarefa** | Um arquivo de código alterado na branch que nenhuma tarefa cita | As tarefas citam caminhos (`in src/Name.cs`); comparar com os arquivos alterados; precisa de lista de exceções (configuração, infraestrutura) | Médio | 3ª |
| **Teste alterado, requisito não** | Mudou o que um teste verifica e o requisito ficou igual | Histórico do Git do teste comparado ao do requisito | Médio | depois |
| **Referência entre features** | Uma feature nova muda uma antiga sem uma nota de referência na antiga (o coração do *spec-anchored*) | Precisa de uma convenção para "a feature B muda a feature A" e para a nota | A definir | depois |
| **Constituição executável** | Princípios DEVE da constituição com verificações (padrões de código proibidos ou obrigatórios, regras de arquitetura) | Precisa de um formato declarativo para as verificações; escopo a definir | A definir | depois |

A regra "teste sem vínculo" encheria de achados um projeto que já existe, em que a maioria dos testes
foi escrita antes de qualquer spec. Antes de criá-la, é preciso um jeito de deixar os testes antigos
de fora.

Já coberto hoje: um teste que passa a falhar aparece em `task-done-without-passing-test`.

Fora de alcance sem IA: uma mudança de comportamento que não altera nenhum teste e não quebra nenhum
teste. A defesa é a disciplina de teste que o Aprumo já cobra (requisito sem teste ligado é achado).

## Adaptadores de linguagem futuros

Toda linguagem abaixo gera JUnit XML, que o Aprumo já lê. O trabalho está em achar os testes e os
vínculos no código, e fazer a identidade do teste bater com o nome do JUnit.

| Linguagem | Convenção de vínculo (a decidir na spec dela) | Resultados | Esforço | Observação |
|---|---|---|---|---|
| **Razor** | Não é linguagem de teste: componentes são testados com bUnit, páginas com testes de integração, ambos em C# | Já cobertos | — | Só documentar. Testes bUnit escritos em `.razor` são um detalhe possível depois |
| **F#** | `[<Trait("Spec", "001/FR-003")>]` em projetos `.fsproj` | TRX, já lido | Pequeno | Junto com o adaptador .NET, quando alguém usar F# |
| **Python** | `@pytest.mark.spec("001/FR-003")` | `pytest --junitxml` | Médio (leitor próprio de decorators; `test_x[caso]` parametrizado conta para `test_x`) | Primeiro, se o scraping ou os workers de IA do Refinei forem em Python |
| **Java + Kotlin** | `@Tag("001/FR-003")` (JUnit 5) | XML do Surefire ou do Gradle | Médio (classe + método do JUnit já batem com a identidade do Aprumo; nomes Kotlin com crase e espaços) | Uma spec para os dois |

## Reforço da distribuição

Deixados de fora da spec 003 de propósito; cada um vale uma spec quando os usuários pedirem
garantias mais fortes que checksums e builds reproduzíveis:

- assinar os binários (e notarizá-los para o macOS);
- prova de origem do build: atestados do GitHub, conferidos com `gh attestation verify` (exige mais
  uma action e as permissões `id-token` e `attestations` no workflow de release).

## Outros frameworks de desenvolvimento guiado por spec

O `internal/core` lê as specs por uma interface (`SpecSource`); o `internal/speckit` é um
adaptador, como o .NET e o Go são para testes. Um segundo framework (por exemplo o OpenSpec, num
repositório fino `<sdd>-aprumo`) entraria ali. Estes formatos do Spec Kit ainda moram no núcleo e
virariam configuráveis nessa hora — não antes, sem um segundo framework real para guiar o desenho:

- o padrão do valor do vínculo (`<chave numérica da feature>/FR-NNN`);
- as marcações `[FR-NNN]` nas linhas de tarefa, usadas pela regra de tarefas;
- o cabeçalho do relatório, que cita o Spec Kit e a versão.
