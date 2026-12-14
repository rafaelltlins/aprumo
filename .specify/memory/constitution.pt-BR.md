# Constituição do Aprumo (pt-BR)

> Cópia de leitura de `constitution.md`, versão 1.0.0. O arquivo em inglês é a única fonte da
> verdade: agentes e comandos do Spec Kit leem só ele. Se os dois divergirem, vale o inglês.
> Termos normativos: **DEVE** = MUST · **NÃO DEVE** = MUST NOT · **DEVERIA** = SHOULD ·
> **PODE** = MAY.

## Princípios fundamentais (Core Principles)

### I. Vereditos determinísticos (Deterministic Verdicts)

Os vereditos do Aprumo DEVEM vir de código determinístico. Com o mesmo conteúdo do repositório,
a mesma configuração e a mesma versão da ferramenta, toda execução DEVE produzir os mesmos
achados, na mesma ordem, com o mesmo código de saída.

- Nenhuma IA/LLM, amostragem heurística, aleatoriedade ou chamada de rede pode influenciar um
  veredito.
- Regras que dependem de histórico (por exemplo, "spec alterada depois do código") DEVEM lê-lo
  do Git de forma determinística e DEVEM documentar como evitam falsos positivos antes de serem
  lançadas.

Justificativa: o Aprumo existe para ser o árbitro não-IA do trabalho guiado por spec. Um veredito
que pode mudar entre execuções não serve para bloquear um merge.

### II. Auditoria somente leitura (Read-Only Auditing)

O Aprumo DEVE apenas ler arquivos. Ele NÃO DEVE executar, compilar ou testar o projeto auditado,
e NÃO DEVE modificar nenhum arquivo do repositório auditado.

- A evidência de testes vem de arquivos de resultado que o projeto já gerou (por exemplo,
  JUnit XML).
- Qualquer escrita (relatórios, caches) DEVE ir para um local de saída configurado
  explicitamente, fora dos artefatos auditados.

Justificativa: ler artefatos mantém o Aprumo rápido, seguro para rodar em hooks e no CI, e
independente do ferramental de cada linguagem auditada.

### III. Bloqueio duro pelo código de saída (Hard Gate Through Exit Codes)

Quando spec, tarefas, testes e código se desalinham, o Aprumo DEVE falhar com código de saída
diferente de zero e com um relatório que nomeie cada achado e o artefato de onde ele veio.

- O bloqueio efetivo DEVE ficar no hook do Git e no CI, guiado pelo código de saída.
- A extensão do Spec Kit é uma camada de conveniência: ela NÃO DEVE ser o único lugar onde uma
  regra é aplicada, porque os hooks do Spec Kit são executados pelo agente e não há garantia de
  que bloqueiem.
- Os códigos de saída DEVEM distinguir "desalinhamento encontrado" de "o Aprumo não conseguiu
  rodar" (entrada ou configuração inválida).

Justificativa: um bloqueio que um agente ou uma pessoa pode pular em silêncio não é um bloqueio.

### IV. Compatibilidade com o Spec Kit sem fork (Spec Kit Compatibility Without Forking)

O Aprumo DEVE se integrar ao GitHub Spec Kit como extensão e NÃO DEVE fazer fork do Spec Kit nem
depender de suas partes internas privadas.

- A extensão DEVE declarar as versões do Spec Kit que suporta (`requires.speckit_version`).
- Os parsers DEVEM ser cobertos por testes feitos com artefatos reais do Spec Kit de cada versão
  suportada.
- Suportar uma nova versão do Spec Kit é uma mudança deliberada, com testes próprios, nunca
  automática.

Justificativa: o Spec Kit segue evoluindo com sua comunidade. Compatibilidade fixada e testes com
artefatos reais tornam as atualizações visíveis, em vez de quebrarem auditorias em silêncio.

### V. Extensibilidade por adaptadores (Adapter-Based Extensibility)

O núcleo DEVE permanecer independente de qualquer framework SDD ou linguagem auditada. Cada
entrada SDD (Spec Kit primeiro) e cada linguagem auditada (.NET primeiro) DEVE ser um adaptador
atrás de uma interface definida.

- Um adaptador de linguagem responde apenas: onde estão os testes marcados com um ID de
  requisito, em qual sintaxe, e onde está o resultado da execução.
- Novas linguagens auditadas são adicionadas neste mesmo projeto. Integrações com outros
  frameworks SDD ficam em repositórios finos com o nome `<sdd>-aprumo`.

Justificativa: o .NET é o primeiro alvo, não o único. Manter o núcleo neutro permite adicionar
JS/TS, Python, Go e outros frameworks SDD sem reescrevê-lo.

### VI. Regras rastreáveis (Traceable Rules — o Aprumo segue o próprio padrão)

Toda regra de auditoria DEVE estar ligada a um requisito em uma spec do Spec Kit e DEVE ser
coberta por testes que mostrem tanto uma violação detectada quanto um caso limpo, sem falso
positivo.

- Quando o Aprumo conseguir auditar os próprios artefatos, o CI dele DEVE rodar o Aprumo neste
  repositório.

Justificativa: um auditor de alinhamento cujos próprios requisitos, tarefas e testes se
desalinham não tem credibilidade.

## Restrições técnicas (Technical Constraints)

- **Idioma do projeto**: todo código, identificadores, nomes de arquivos, configuração e
  comentários de código DEVEM estar em inglês.
- **O inglês é a fonte da verdade**: todo documento é escrito em inglês, e agentes e comandos do
  Spec Kit DEVEM ler e editar apenas os arquivos em inglês.
- **Cópias de leitura em pt-BR**: documentos voltados a pessoas (arquivos em `docs/`, o README e
  esta constituição) DEVEM ter uma cópia pt-BR ao lado do original, com o sufixo `.pt-BR.md`.
  A cópia é só apoio de leitura: DEVE ter o mesmo conteúdo e a mesma versão do arquivo em
  inglês, DEVE ser atualizada no mesmo commit de qualquer mudança no arquivo em inglês e nunca é
  usada como entrada. Se os dois divergirem, vale o arquivo em inglês.
- **Linguagem de implementação**: o núcleo DEVE ser escrito em Go.
- **Distribuição**: o Aprumo DEVE ser distribuído como um único executável multiplataforma, que
  não exige runtime de linguagem no CI e pode ser chamado de um hook do Git.
- **Formato da evidência de testes**: os adaptadores DEVERIAM ler um formato comum de resultados
  (de preferência JUnit XML); outros formatos nativos são adicionados por adaptador quando
  houver justificativa.
- **Nomes**: núcleo `aprumo`; extensão `spec-kit-aprumo` com id `aprumo` e comandos
  `speckit.aprumo.<comando>`.
- **Scripts**: scripts do projeto voltados ao PowerShell DEVEM exigir PowerShell 7 ou superior.
- **Trabalho de terceiros**: ideias de outros projetos (por exemplo, spec-family, ONP Spec Driven)
  PODEM inspirar o Aprumo, mas seu código e seus textos NÃO DEVEM ser copiados, a menos que a
  licença permita e a atribuição exigida seja mantida.
- **Licença**: o Aprumo é distribuído sob a licença MIT.

## Fluxo de desenvolvimento e portões de qualidade (Development Workflow & Quality Gates)

- As features seguem o fluxo do Spec Kit: specify → (clarify) → plan → tasks → implement. Cada
  plano DEVE passar por um Constitution Check com estes princípios antes de as tarefas serem
  geradas.
- O escopo cresce em passos pequenos e entregáveis. A primeira versão mira as três regras
  centrais: requisito sem teste, teste órfão e tarefa concluída sem teste passando.
- Toda mudança em uma regra ou parser DEVE incluir testes com artefatos de fixture; uma mudança
  que altere achados existentes DEVE dizer isso no pull request.
- O determinismo (Princípio I) DEVE ser verificado por testes que rodam a mesma auditoria mais de
  uma vez e comparam as saídas.
- As mudanças chegam à `main` por pull requests; o CI DEVE estar verde antes do merge.

## Governança (Governance)

Esta constituição prevalece sobre as demais práticas do projeto. Se outro documento conflitar com
ela, vale esta até que seja alterada.

- **Alterações** são feitas por pull request que edita este arquivo, explica o motivo e atualiza
  a versão e a data de Last Amended, junto com a cópia pt-BR. Mudanças que afetem features
  existentes DEVEM descrever a migração.
- **Versionamento** segue o versionamento semântico: MAJOR para remover ou redefinir um
  princípio, MINOR para adicionar um princípio ou seção ou ampliar a orientação de forma
  relevante, PATCH para esclarecimentos e redação.
- **Conformidade**: todo Constitution Check de plano e toda revisão de pull request DEVEM
  verificar estes princípios. Qualquer desvio DEVE ser registrado, com justificativa, no
  complexity tracking do plano.

**Versão**: 1.0.0 | **Ratificada em**: 2026-12-14 | **Última alteração**: 2026-12-14
