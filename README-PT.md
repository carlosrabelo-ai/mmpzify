# mmpzify

Uma CLI em Go que converte arquivos ProTracker MOD de 31 samples, SoundTracker MOD de 4 canais e 15 samples e módulos ScreamTracker III (S3M) em projetos LMMS `.mmp` (schema 1.2) com samples WAV externos de 16 bits.

## Destaques

- Entrada ProTracker MOD de 31 samples, SoundTracker MOD de 4 canais e 15 samples e módulos ScreamTracker III (S3M), incluindo samples S3M de 16 bits/estéreo e pan inicial esquerda/direita por canal.
- Saída LMMS `.mmp` schema 1.2 com samples WAV PCM externos de 16 bits.
- Notas, automação de tempo, loops de sample, automação de volume e pan, efeitos de pitch (incluindo arpeggio, portamento com glissando, waveforms de vibrato/tremolo e finetune), offsets de sample, retrigger e atraso de nota.
- Tratamento determinístico de slides de volume com dois nibbles e múltiplos efeitos de jump; avisos são emitidos apenas para efeitos não suportados e dados fora de faixa.
- Emulação determinística do filtro `E0x` e snapshots de invert-loop `EFx` como variantes externas de sample, além de offsets `9xx` que preservam o loop.
- Comandos de depuração `inspect` e `plan`.
- XML determinístico e gravação atômica da saída.
- Códigos de diagnóstico e códigos de saída estáveis.

## Requisitos

- Go 1.23+
- GNU Make
- LMMS 1.2.2+ apenas para verificações opcionais de reprodução

## Build e Testes

```bash
make build
make build-linux
make build-windows
make test
make quality
```

`make build` gera os dois executáveis: Linux amd64 em `bin/mmpzify` e Windows amd64 em `bin/mmpzify.exe`. `make build-linux` e `make build-windows` geram cada alvo individualmente. `make install` instala `bin/mmpzify` em `~/.local/bin`, e `make uninstall` remove o binário instalado.

O workflow **Build and release binaries** do GitHub Actions pode ser disparado manualmente na aba Actions (`workflow_dispatch`), publica os artefatos `mmpzify-linux-amd64` e `mmpzify-windows-amd64` e cria ou atualiza o GitHub release `v<version>` com os dois executáveis.

## Entradas Suportadas e Limitações

Entradas suportadas:

- Arquivos ProTracker MOD de 31 samples com os seguintes valores mágicos e contagens de canais:

| Mágica | Canais |
| --- | ---: |
| `M.K.`, `M!K!`, `M&K!`, `N.T.`, `4CHN`, `FLT4` | 4 |
| `6CHN` | 6 |
| `8CHN`, `CD81`, `OKTA`, `OCTA` | 8 |
| `TDZ1`, `TDZ2`, `TDZ3` | 1, 2, 3 |
| `<d>CHN` (`d` é `1`..`9`) | `d` |
| `<dd>CH` ou `<dd>CN` (`dd` é `10`..`32`) | `dd` |

- Arquivos SoundTracker MOD de 15 samples: 4 canais, 15 samples, sem magic, 64 linhas por pattern.
- Módulos ScreamTracker III (S3M), detectados pelo conteúdo (`0x1A`/`0x10` nos bytes de header e assinatura `SCRM` em `0x2C`) independentemente da extensão do arquivo: patterns empacotados, listas de ordem, samples PCM mono/estéreo de 8 e 16 bits não empacotados (de-planarizados e intercalados), pan inicial esquerda/direita por canal a partir de `channelSettings` (`0..7` esquerda, `8..15` direita) e efeitos `A`/`B`/`C`/`D`/`E`/`F`/`G`/`H`/`I`/`J`/`K`/`L`/`O`/`Q`/`R`/`S`/`T`/`U`/`X`, com subcomandos especiais `S1x`/`S3x`/`S4x`/`S8x`/`SCx`/`SDx`.

Limitações:

- Layouts `FLT8` são rejeitados.
- O suporte a SoundTracker de 15 samples cobre somente o layout de 4 canais; outras contagens de canais nesse formato não são suportadas (`--assume-channels` continua sendo uma sobreposição da CLI).
- MED, DigiBooster, Sonic Arranger, formatos synth/chip, XM e IT não são suportados.
- O suporte a S3M cobre samples PCM mono/estéreo de 8 e 16 bits não empacotados, canais PCM ativos e pan inicial por canal; instrumentos OPL/Adlib são ignorados com aviso, configurações de canal Adlib são ignoradas com aviso, samples DP30ADPCM são rejeitados (`E_UNSUPPORTED_S3M_SAMPLE`), e comandos S3M `M`/`N` (volume/slide de canal), `P` (panning slide), `V`/`W` (volume/slide global), `Y` (panbrello), `Z` (MIDI macro) e subcomandos `S0x`/`S2x`/`S5x`/`S6x`/`S9x`/`SAx`/`SBx`/`SEx`/`SFx` são reportados como avisos.
- A saída é somente `.mmp` schema 1.2: sem `.mmpz`, sem schema 1.3 e sem samples embutidos.
- O `convert` aceita um ou mais arquivos de entrada posicionais (por exemplo, um glob expandido pelo shell), mas varredura de diretórios, travessia recursiva, modo batch com diretório de saída, jobs paralelos, watch mode e dry-run não são suportados.
- Efeitos não suportados e valores fora de faixa são reportados como diagnósticos; efeitos MOD implementados (glissando, waveforms de vibrato/tremolo, slides de volume com dois nibbles e múltiplos jumps em uma linha) são aplicados sem esses avisos.
- A emulação do filtro `E0x` e do invert-loop `EFx` usa variantes de sample amostradas no gatilho da nota (low-pass de 3275 Hz; mutações de invert-loop são fotografadas por nota): notas sustentadas não são filtradas ou mutadas retroativamente até a próxima nota. Offsets `9xx` dentro de um loop preservam a reprodução concatenando a cauda restante e a região de loop.

## Uso da CLI

```bash
./bin/mmpzify --version
./bin/mmpzify --help
./bin/mmpzify inspect testdata/mod/one_sample.mod
./bin/mmpzify plan testdata/mod/one_sample.mod
./bin/mmpzify convert testdata/mod/one_sample.mod
./bin/mmpzify convert testdata/mod/one_sample.mod --output build/song.mmp
./bin/mmpzify inspect testdata/mod/fifteen_sample.mod
./bin/mmpzify plan testdata/mod/fifteen_sample.mod
./bin/mmpzify convert testdata/mod/fifteen_sample.mod --output build/fifteen.mmp
./bin/mmpzify inspect testdata/s3m/one_sample.s3m
./bin/mmpzify plan testdata/s3m/one_sample.s3m
./bin/mmpzify convert testdata/s3m/one_sample.s3m --output build/s3m.mmp
./bin/mmpzify convert ~/mod/*.mod --overwrite
```

- Regra de saída padrão: `<input dir>/<stem>/<stem>.mmp`, dentro de uma pasta com o nome da entrada sem extensão.
- Diretório padrão de samples: essa pasta de saída quando `--output` é omitido, então os WAVs ficam diretamente ao lado do `.mmp`; com `--output` explícito, `<output stem>.samples`.
- O `convert` aceita um ou mais arquivos de entrada e os processa na ordem dos argumentos; globs do shell, como `~/mod/*.mod`, são expandidos pelo shell antes do `mmpzify` executar.
- Com múltiplos inputs, cada input usa sua própria pasta de saída padrão, com os WAVs diretamente dentro dela. `--sample-dir` se aplica a todos os inputs, e `--overwrite` se aplica por input.
- `--output`/`-o` é válido somente com um único input; com múltiplos inputs falha com `mmpzify: --output requires a single input` e exit `2`.
- Uma falha por input não interrompe os inputs restantes; o processo termina com o código do primeiro input que falhou. Erros de uso retornam exit `2` antes de gravar qualquer arquivo.
- A saída humana imprime um bloco de resumo de quatro linhas por input convertido com sucesso; `--json` imprime um objeto JSON por input convertido com sucesso, um por linha.
- `./bin/mmpzify --version` imprime `mmpzify 0.1.0`, e `./bin/mmpzify --help` imprime uso e flags.

Flags:

| Flag | Padrão | Significado |
| --- | --- | --- |
| `--output`, `-o <path>` | `<input dir>/<stem>/<stem>.mmp` | Caminho de saída `.mmp` (somente um input) |
| `--sample-dir <dir>` | pasta de saída padrão, ou `<output stem>.samples` com `--output` | Diretório compartilhado de WAVs externos para todos os inputs |
| `--wav-rate <hz>` | `0` | Sobrescreve a taxa de amostragem do WAV (`0` usa a taxa do sample) |
| `--interp 0\|1\|2` | `1` | Modo de interpolação do AFP |
| `--assume-channels N` | `0` | Sobrescreve a contagem de canais do MOD (`1..32`); ignorado para S3M |
| `--dxx-wrap` | desligado | Faz `Dxx` na última ordem voltar à ordem 0 |
| `--max-rows N` | `1000000` | Limite de segurança de linhas do sequenciador |
| `--strict` | desligado | Promove avisos a erros |
| `--json` | desligado | Imprime saída legível por máquina |
| `--overwrite` | desligado | Substitui arquivo de saída ou sample existente |

Códigos de saída:

| Código | Significado |
| ---: | --- |
| `0` | Sucesso |
| `2` | Uso ou argumentos inválidos |
| `3` | Entrada ausente ou ilegível |
| `4` | Erro de parsing ou sequenciamento (incluindo avisos promovidos por strict) |
| `5` | Erro de exportação ou gravação |
| `7` | Limite de segurança excedido (`E_INPUT_TOO_LARGE`, `E_ROW_LIMIT`, `E_XML_TOO_LARGE`) |

## Compatibilidade com LMMS

Projetos schema 1.2 funcionam no LMMS 1.2.2 ou mais recente. Caminhos WAV externos são gravados como caminhos absolutos. Abra o `.mmp` gerado manualmente no LMMS e pressione play para verificar a reprodução.

## Desenvolvimento

Estrutura do projeto:

```text
.
├── go.mod
├── Makefile
├── .make/
├── bin/
├── LICENSE
├── mmpzify/
│   ├── cmd/mmpzify/main.go
│   └── internal/
│       ├── cli/
│       ├── tracker/
│       ├── mod/
│       ├── s3m/
│       ├── sequencer/
│       ├── lmms/
│       ├── wav/
│       ├── diag/
│       ├── textcodec/
│       └── version/
├── testdata/
│   ├── mod/
│   └── s3m/
├── specs/
│   ├── INDEX.md
│   └── 000-constitution.md
├── README.md
└── README-PT.md
```

A suíte de especificações fica em `specs/`; comece por `specs/INDEX.md` e `specs/000-constitution.md`.

```bash
go test ./...
make quality
```

## Licença

Licença MIT. Veja [LICENSE](LICENSE).
