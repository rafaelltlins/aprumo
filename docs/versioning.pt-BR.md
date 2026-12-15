# Política de versões

> Cópia de leitura em português de [versioning.md](versioning.md). O arquivo em inglês é a fonte
> da verdade; se os dois divergirem, vale o inglês.

O Aprumo segue o [Versionamento Semântico 2.0.0](https://semver.org/lang/pt-BR/). Uma versão é
`MAJOR.MINOR.PATCH`, com uma parte de pré-lançamento opcional (`0.1.0-rc.1`). Esta página diz o
que cada tipo de versão pode mudar, para você decidir quando atualizar a versão que fixou.

## Contrato público

Estas são as partes do Aprumo em que o seu repositório, o seu CI ou os seus scripts podem
confiar:

1. **Linha de comando**: os comandos (`audit`, `version`, `help`), suas opções e os códigos de
   saída (0 sem apontamentos, 1 com apontamentos, 2 não conseguiu rodar).
2. **Arquivo de configuração**: o `aprumo.yml`, suas chaves, o significado delas e os valores
   padrão.
3. **Convenções de vínculo**: como os testes apontam para requisitos em cada linguagem
   (`[Trait("Spec", …)]`, linhas `// Spec:`, …) e como as tarefas citam requisitos (`[FR-NNN]`).
4. **Associação de resultados**: quais arquivos de resultado são lidos e como um resultado é
   associado a um teste.
5. **Regras**: o conjunto de regras, se cada uma vem ligada por padrão e o que cada uma aponta.
6. **Relatório JSON**: o esquema do relatório gerado com `--json`.
7. **Arquivos da versão**: os nomes e formatos dos arquivos que uma versão publica
   ([contracts/release.md](../specs/003-release-distribution/contracts/release.md)).

O texto das mensagens feitas para pessoas (o relatório em texto, o `message` do relatório JSON, as
mensagens de erro) não faz parte do contrato.

## O que cada versão pode mudar

| Versão | Pode conter | Antes da 1.0.0 | A partir da 1.0.0 |
|---|---|---|---|
| Patch | Só correções de defeitos | `0.1.0` → `0.1.1` | `1.2.0` → `1.2.1` |
| Minor | Acréscimos que não quebram nada: regras opcionais, linguagens novas, opções novas, campos JSON opcionais novos | `0.1.1` → `0.2.0` | `1.2.1` → `1.3.0` |
| Que quebra | Qualquer coisa que quebre o contrato | minor: `0.2.0` → `0.3.0` | major: `1.3.0` → `2.0.0` |

Antes da `1.0.0`, uma mudança que quebra aumenta o número minor; a partir da `1.0.0`, o major.
Enquanto o Aprumo estiver abaixo da `1.0.0`, leia as notas antes de ir para uma minor nova.

### Mudanças que quebram

Uma mudança **quebra** quando pode fazer um repositório existente, sem alteração:

- passar a falhar na auditoria, depois de passar;
- deixar de rodar (código de saída 2); ou
- quebrar um script, porque algo que ele pode ler foi removido ou renomeado: um campo do relatório
  JSON, um comando, uma opção ou um código de saída.

Uma mudança que rejeita uma entrada que o contrato dizia ser válida quebra.

### Correções

Uma versão patch só corrige defeitos. Uma correção que faz o Aprumo voltar a cumprir a sua spec ou
um contrato publicado é patch mesmo quando faz um repositório sem alteração falhar. Essa correção
não quebra, mas a linha dela nas notas (no grupo `Fixed`) avisa:

- **"may add findings"** (pode trazer novos apontamentos): a correção pode mostrar apontamentos
  que o defeito escondia;
- **"may stop with exit 2"** (pode parar com exit 2): a correção faz o Aprumo parar com uma
  entrada que o contrato já dizia ser inválida, mas que era aceita por engano.

### Regras novas são opcionais

Uma regra nova sai **desligada por padrão** numa versão minor, então atualizar nunca traz
apontamentos de uma regra que você não pediu. Ligar uma regra por padrão depois é uma mudança que
quebra. Toda regra opcional:

- é anunciada nas notas da versão que a acrescenta;
- aparece na tabela de regras do README, que diz se cada regra vem ligada ou desligada;
- pode ser ligada pelo arquivo de configuração. A forma de ligar regras será definida pela
  primeira feature que acrescentar uma regra opcional.

Linguagens novas também são acréscimos: um repositório que não usa a linguagem nova não vê
diferença.

### `schemaVersion` do JSON

O `schemaVersion` do relatório JSON mantém o significado que o
[contrato do relatório](../specs/001-minimal-audit-cli/contracts/report.schema.json) da spec 001
dá a ele. Ele não depende da versão do Aprumo e só muda com uma mudança que quebra o relatório
JSON.

### Descontinuação

O que for sair do contrato público deve antes ser anunciado como **Deprecated** nas notas de uma
versão anterior. A partir da `1.0.0`, esse anúncio tem de vir pelo menos uma versão antes da
remoção. O lugar do anúncio são as notas da versão.

### Pré-lançamentos

Pré-lançamentos (`0.1.0-rc.1`, `0.2.0-beta.2`) servem para experimentar uma versão antes da
final. Eles aparecem como pré-lançamento no GitHub, nunca viram "latest" e seguem as mesmas regras
da versão que preparam.

## Exemplos

| # | Mudança | Parte do contrato | Tipo |
|---|---|---|---|
| 1 | Um teste ligado com o nome do atributo escrito errado contava como ligado; a correção deixa de contá-lo ("may add findings") | Convenções de vínculo | Patch |
| 2 | Uma falha com um arquivo TRX válido é corrigida | Associação de resultados | Patch |
| 3 | Um valor de configuração que o contrato já dizia ser inválido era aceito por engano; agora para com exit 2 ("may stop with exit 2") | Configuração | Patch |
| 4 | Um erro de digitação na mensagem de um apontamento é corrigido | nenhuma (mensagens não são contrato) | Patch |
| 5 | Uma regra opcional nova, `spec-without-tasks`, desligada por padrão | Regras | Minor |
| 6 | Suporte a auditar testes em Python | Convenções de vínculo | Minor |
| 7 | Um campo opcional novo, `duration`, no relatório JSON | Relatório JSON | Minor |
| 8 | Uma opção nova, `--quiet` | Linha de comando | Minor |
| 9 | A chave de configuração `tests.results` é renomeada | Configuração | Quebra |
| 10 | Uma regra existente passa a apontar um caso que a spec dela nunca cobriu (por exemplo testes sem nenhum vínculo), sem ser opcional | Regras | Quebra |
| 11 | O código de saída 2 vira 3 para erros de configuração | Linha de comando | Quebra |
| 12 | Arquivos de resultado JUnit XML deixam de ser lidos por padrão | Associação de resultados | Quebra |
| 13 | O campo JSON `subject` passa a se chamar `id` (e o `schemaVersion` muda) | Relatório JSON | Quebra |
| 14 | Um pacote muda de `.tar.gz` para `.tar.xz` | Arquivos da versão | Quebra |
| 15 | Um vínculo do NUnit escrito numa forma que o contrato permite deixa de ser lido | Convenções de vínculo | Quebra |

## Changelog e notas da versão

O [CHANGELOG.md](../CHANGELOG.md) segue o [Keep a Changelog](https://keepachangelog.com/pt-BR/1.1.0/)
e fica só em inglês. As notas de cada versão são a seção dela no changelog.

- Todo pull request que muda o contrato público, corrige um defeito ou muda o README acrescenta
  uma linha em `Unreleased`. Quem revisa confere; nenhuma automação faz isso.
- Grupos: `Breaking`, `Added`, `Changed`, `Deprecated`, `Removed`, `Fixed`, `Security`. Toda
  mudança que quebra entra em `Breaking`, com os passos para migrar.
- Um pré-lançamento sem seção própria usa a seção da versão que prepara.

## Retirar uma versão (yank)

Versões publicadas nunca são apagadas e seus arquivos nunca são substituídos. Quando o mantenedor
julga que uma versão tem um defeito grave (um veredito errado, uma falha com entrada válida, um
problema de segurança, ou um arquivo publicado que não bate com o que a tag gera), a versão é
**retirada** (yank), nesta ordem:

1. A correção é publicada como uma versão nova, normalmente o próximo patch.
2. ` [YANKED]` é acrescentado ao título da versão com defeito no GitHub.
3. As notas dela ganham um aviso que diz o defeito e a versão que o corrige.
4. O título dela no `CHANGELOG.md` é marcado `[YANKED]`.

Os arquivos continuam disponíveis para download, então instalações fixadas continuam funcionando
até você atualizar. Pré-lançamentos são retirados do mesmo jeito.

**Exceção de segurança**: quando é preciso parar de usar uma versão na hora, a retirada pode vir
antes da correção, com um aviso para parar de usar a versão e dizendo que a correção vem aí. O
aviso é atualizado com o nome da correção quando ela sai.

**"Latest"** é sempre a maior versão estável não retirada. Um pré-lançamento, uma versão estável
menor que a latest atual ou uma versão retirada nunca vira latest. Quando a latest é retirada, a
correção dela (publicada antes) é a nova latest; depois de uma retirada de segurança que vem antes
da correção, o mantenedor move a latest para a maior versão estável não retirada
(`gh release edit <tag> --latest`).

## Para o mantenedor: publicar uma versão

1. Confira que a `main` tem todas as mudanças da versão e que o CI está verde.
2. Num pull request, transforme o `## [Unreleased]` do `CHANGELOG.md` em
   `## [X.Y.Z] - AAAA-MM-DD`, acrescente um `## [Unreleased]` vazio acima e faça o merge.
3. A partir do commit do merge na `main`, envie a tag: `git tag vX.Y.Z && git push origin vX.Y.Z`.
   Tags de pré-lançamento (`vX.Y.Z-rc.N`) podem sair de qualquer branch.
4. Acompanhe o workflow Release. Ele só publica a versão quando todas as conferências, builds e
   envios deram certo.

Regras:

- **Tags nunca são movidas nem reaproveitadas.** Uma versão errada é retirada e corrigida com uma
  versão nova. Proteger as tags `v*` nas regras do repositório é recomendado para garantir isso.
- **Envie as tags de versão uma de cada vez.** As execuções de release esperam umas pelas outras,
  mas o GitHub guarda só uma execução na espera: com três tags ou mais de uma vez, uma execução em
  espera é cancelada. Ela não publica nada; rode-a de novo.
- **Uma execução que falha** deixa no máximo um rascunho invisível. A próxima execução para essa
  tag falha e diz para apagar o rascunho: `gh release delete vX.Y.Z`, e depois rode a release de
  novo.
