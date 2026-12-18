# ara1980 · Grape Harvest Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Variedades, maturação e o caderno de vindima das suas fileiras.**

## O que faz

Acompanha variedades de uva contra suas janelas típicas de Brix e transforma leituras de campo (Brix, pH, acidez total) mais número de videiras e carga em um caderno de vindima: estado de maturação, dias até a janela de colheita, estimativas de açúcar e álcool potencial, produção esperada, caixas de 20 kg e volume de suco, com alertas honestos de campo.

## Demo (determinística, offline)

```bash
./bin/ara1980 demo
./bin/ara1980 harvest exemplo/harvest.json
```

```json
{
  "variety": "merlot",
  "status": "in_window",
  "target_brix": "22.5-24.5",
  "days_to_window": 0,
  "window_days_left": 6,
  "sugar_g_l": 245,
  "potential_alcohol_pct": 12.9,
  "brix_acid_ratio": 3.77,
  "yield_kg": 1176,
  "crates_20kg": 59,
  "juice_l": 800,
  "warnings": []
}
```

![Print da interface](assets/print.png)

Gráfico gerado pela própria ferramenta (`./bin/ara1980 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1980 serve        # http://127.0.0.1:19800
./bin/ara1980 --version
make check
```

Depois abra o endereço impresso (só 127.0.0.1). A interface é trilíngue: inglês padrão, com seletor PT/ES e preferência salva.

## API local

| Endpoint | Descrição |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1980","porta":19800}` |
| `GET /api/demo` | resultado determinístico da demo |
| `POST /api/harvest` | cálculo principal, corpo JSON como `exemplo/harvest.json` |

Todos os endpoints são JSON local; nada sai da sua máquina.

## Testes

```bash
make check
```

Os testes cobrem os cálculos do núcleo, validação, determinismo do gráfico, a página trilíngue (mesmas chaves i18n em EN/PT/ES) e os três READMEs.

## Privacidade

Local-first: escuta só em 127.0.0.1, zero dependências, sem CDN, sem telemetria, sem rede externa.

## Limites honestos

Caderno de campo, não orientação enológica profissional: as janelas de Brix são faixas típicas, açúcar/álcool/suco são estimativas grosseiras e a maturação também depende de sementes, cascas, sabor e clima. Para decisões comerciais de vindima, consulte enólogo/agrônomo qualificado e as regras locais.

## Licença

MIT © 2026 allyxzs
