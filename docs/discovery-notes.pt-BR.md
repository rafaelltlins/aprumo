# Aprumo — Notas de descoberta (pt-BR)

> Registro vivo da discussão. Base para a fase de spec. Versão em inglês: `discovery-notes.md`.
> Legenda: ✅ decidido pelo autor · 💡 proposta aceita por padrão (sem objeção; revisável na spec) · ❓ em aberto · ⚠️ verificar

---

## 0. Convenção de idioma ✅

- Projeto **open-source**: código 100% em inglês (identificadores, arquivos, configuração, tudo); **comentários em inglês**.
- Documentação em **inglês + cópia em pt-BR** (como este par de arquivos).
- ✅ O inglês é a **única fonte da verdade**: agentes e Spec Kit leem só os arquivos em inglês. A cópia pt-BR é apoio de leitura para o autor, sincronizada no mesmo commit; se divergirem, vale o inglês.

## 1. O que é

- ✅ Auditor **spec-anchored**: código determinístico (não IA) que confere continuamente se **spec, tarefas, testes e código** estão alinhados e **reprova** quando algo se desalinha.
- ✅ Começa como **extensão do GitHub Spec Kit**, sem fork (o Spec Kit segue evoluindo com a comunidade; o Aprumo mantém compatibilidade).
- ✅ Primeira linguagem auditada: **.NET**. Evolui no **mesmo projeto** para outras linguagens (JS/TS, Python, Go…).
- ✅ Futuro: integrações com outros SDDs (ex.: OpenSpec) em repositórios finos com nome padronizado (`<sdd>-aprumo`).
- ✅ Prioridade: construído **antes do Refinei**; Refinei e portal de notícias serão os primeiros usuários.
- Inspirações permitidas (ideias, não reprodução): ONP Spec Driven (MIT), spec-family (MIT), spectest, reqnroll-bdd.

## 2. Nome ✅

- **Aprumo** ("aprumar" = pôr no prumo, alinhar).
- Checagem de disponibilidade (13/12/2026): livre no catálogo do Spec Kit, NuGet, npm, PyPI; no GitHub só projetos pessoais sem relação.
  - Descartados: **Plumb** e **Prumo** (nicho de ferramentas de IA para código já ocupado por projetos com a mesma metáfora); Plumbline (npm/PyPI ocupados, projetos de IA); Plomada (livre; segunda opção).
- Nomes planejados: núcleo `aprumo`; extensão `spec-kit-aprumo` (inicialmente dentro do repositório do núcleo); id da extensão `aprumo` → comandos `/speckit.aprumo.<comando>`.
- ⚠️ Não verificado: registro de marca e domínios.

## 3. O que verificar (regras de auditoria) 💡

- Requisito (FR-xxx / história / critério de aceite) **sem teste**.
- Teste **órfão** (aponta para requisito inexistente).
- Tarefa marcada como concluída **sem teste passando** que a comprove.
- Spec alterada **depois** do código (possível desatualização — via histórico do Git).
- Feature nova que altera uma antiga **sem nota de referência** na antiga (núcleo do *spec-anchored*).
- Princípios **DEVE** da constituição com **verificação executável** (padrões proibidos/obrigatórios no código, regras de arquitetura).
- Suposições e perguntas em aberto bloqueando conclusão (ideia do ONP) — ❓ avaliar como mapear para os artefatos do Spec Kit (`/speckit.clarify`).
- 💡 Primeira versão mínima: requisito sem teste, teste órfão, tarefa concluída sem teste.

## 4. Arquitetura 💡

```text
aprumo
├── core          → modelo (Requirement, Task, TestEvidence, Rule), regras, relatórios, código de saída
├── sdd inputs    → leitor do Spec Kit (spec.md, tasks.md, constitution.md) [futuro: OpenSpec…]
├── languages     → .NET: marcações nos testes (xUnit/NUnit/MSTest) + resultados [futuro: JS/TS, Python, Go…]
└── outputs       → CLI, hook do Git, modelos de CI, extensão do Spec Kit
```

- Cada linguagem nova = **adaptador** que responde: (1) onde estão os testes marcados com o ID do requisito e em qual sintaxe; (2) onde está o resultado da execução.
- 💡 Formato comum de resultados: **JUnit XML** (quase todo framework gera; `dotnet test` via logger). ❓ Também ler TRX nativo do .NET?
- 💡 Convenção de vínculo teste ↔ requisito em .NET: atributo (ex.: `[Trait("Spec", "FR-003")]`) ou ID no nome do teste — decidir na spec.
- O auditor **só lê** arquivos; não executa a linguagem auditada.

## 5. Linguagem de implementação ✅

- ✅ **Decidido (14/12/2026): Go.** Novidade para o autor, que quer aprender.
- Autor: "pode ser na linguagem que melhor for".
- Requisitos: executável único, multiplataforma, sem runtime instalado no CI, fácil de rodar em hook do Git.
- 💡 Recomendação: **Go** (binário único e estático por natureza, ótimo para CLIs, distribuição trivial; interesse prévio do autor em aprender Go).
- Alternativa: **C# com Native AOT** (familiaridade do autor; também gera executável único). Pode ainda ser distribuído como `dotnet tool` no NuGet.
- Descartados para o núcleo: Python/Node (exigem runtime no CI).
- Observação: `dotnet tool` é só uma **forma de distribuição** de CLIs .NET; não é necessário para auditar projetos .NET.

## 6. Spec Kit — sistema de extensões (estudo de 13/12/2026, v1.5.0 de 09/12/2026)

- Manifesto `extension.yml`: `schema_version`, `extension` (id, name, version, description…), `requires.speckit_version` (faixa de compatibilidade), `provides` (commands, scripts, templates, config), `hooks`, `events`.
- Comandos da extensão: padrão `speckit.<id>.<comando>`.
- Hooks `before_`/`after_` para specify, plan, tasks, implement, analyze, checklist, clarify, constitution, converge. Registrados em `.specify/extensions.yml`.
- ⚠️ Hooks do núcleo são **executados pelo agente** lendo o template (baseados em prompt). `optional: false` existe ("Automatic Hook"), mas **não está documentado se uma falha bloqueia** o fluxo.
  - ✅ Consequência: o **bloqueio duro** fica no **hook do Git e no CI** (código de saída). A extensão é a camada fina de conveniência.
- Eventos de runtime do agente (`session_start`, `post_tool_use`, `stop`…) executam scripts diretamente.
- Instalação: `specify extension add --dev <pasta>` (desenvolvimento), `--from <url>` (zip de release). Catálogo próprio possível.
- Publicação no catálogo da comunidade: via issue "Extension Submission" (não por PR); repositório público com `extension.yml`, README, LICENSE; download por zip de tag ou asset de release (permite monorepo).
- ⚠️ Comportamento das extensões ao atualizar o Spec Kit: não documentado → fixar versão, testes do parser com artefatos reais, atualizar deliberadamente.
- ⚠️ v1.5.0 declara PowerShell 5.1 obsoleto; próxima versão menor exigirá PowerShell 7+.

## 7. Ecossistema (extensões da comunidade no mesmo tema)

- **spec-family** (spec-graph + spec-guard): a mais próxima; determinística, MIT, Node; tags `@spec-item` em requisitos; `testPrefixes` para JS/Python/Go. Sem .NET.
- **gates** (Quality Gates): portões em Bash (agente, Git, CI); blocos `accept` em tasks.md; usa só código de saída.
- **checkwright**: evidência de execução de teste por tarefa; Rust/Bash; Apache-2.0.
- Outras relacionadas: spectest, ci-guard, sync, reconcile, reqnroll-bdd (.NET/BDD), bdd, arch-governance, flow-forward, speckit-inventory, docguard.
- **Lacuna:** nenhuma verificada com suporte a .NET (`dotnet test`, xUnit, TRX). Catálogo da comunidade não é auditado; muitas extensões são jovens.

## 8. Decidido após a descoberta ✅

- Linguagem de implementação: **Go** (14/12/2026).
- Licença: **MIT** (14/12/2026).
- Constituição v1.0.0 ratificada: `.specify/memory/constitution.md` (cópia pt-BR ao lado).

## 9. Em aberto ❓

- Convenção exata de marcação de testes em .NET.
- JUnit XML, TRX ou ambos.
- Formato de configuração (`aprumo.yml`?) e de relatório (texto, JSON, anotações de CI).
- Como detectar "spec alterada depois do código" e "feature que altera outra" sem falsos positivos.
- Escopo da v0.
