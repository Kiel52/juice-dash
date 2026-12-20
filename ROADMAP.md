# Plano de evolução

O objetivo é abrir um jogo instalado em poucos passos, inclusive usando o PC na TV.

## 0.2 — Base inicial
- Biblioteca local, favoritos e personalização das capas.
- Cadastro por pasta ou executável e consulta de artes pela Steam.

## 0.3 — Prioridades da beta
- Abrir um jogo pelo clique na capa e permitir corrigir o executável selecionado.
- Separar a varredura da biblioteca, a abertura de jogos e os diálogos do Windows.
- Combinar os manifestos das lojas com pastas de jogos, atalhos e entradas do Windows.
- Tornar a seleção visível pelo mouse, setas, WASD e controle, com atalhos opcionais.

### Validação antes de considerar a versão estável
- [ ] Testar em Windows 10 e 11 com nomes de pastas acentuados e mais de uma unidade.
- [ ] Abrir e cancelar ambos os seletores, inclusive durante uma busca.
- [ ] Iniciar um jogo da Steam, um da Epic e um executável local. Conferir o retorno ao launcher.
- [ ] Verificar a detecção após instalar ou remover um jogo com a dashboard aberta.
- [ ] Testar controle físico, troca de foco, TV e monitores com escalas diferentes.
- [ ] Medir o tempo até a primeira capa em bibliotecas pequenas e grandes.

## Próximas etapas, sem data prevista

1. **Distribuição segura** — publicar versões pelo GitHub Releases, assinar os pacotes, validar a assinatura antes de instalar, preservar as preferências e testar recuperação após falha. A 0.2 e a 0.3 ainda precisam de atualização manual.
2. **Biblioteca** — melhorar a escolha entre executáveis, reduzir duplicatas e permitir organizar coleções por gênero, loja e perfil.
3. **Experiência de console** — ampliar navegação por controle, calibrar animações e oferecer início opcional com o Windows.
4. **Integrações** — avaliar conquistas sincronizadas via APIs oficiais e consentimento do usuário.
