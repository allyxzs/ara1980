# ara1980 · Grape Harvest Notebook

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

**Variedades, madurez y el cuaderno de vendimia de tus hileras.**

## Qué hace

Sigue variedades de uva frente a sus ventanas típicas de Brix y convierte lecturas de campo (Brix, pH, acidez total) más número de cepas y carga en un cuaderno de vendimia: estado de madurez, días hasta la ventana de cosecha, estimaciones de azúcar y alcohol potencial, producción esperada, cajas de 20 kg y volumen de jugo, con avisos honestos de campo.

## Demo (determinista, sin conexión)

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

![Captura de la interfaz](assets/print.png)

Gráfico generado por la propia herramienta (`./bin/ara1980 grafico assets/grafico.svg`):

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1980 serve        # http://127.0.0.1:19800
./bin/ara1980 --version
make check
```

Luego abre la dirección impresa (solo 127.0.0.1). La interfaz es trilingüe: inglés por defecto, con selector PT/ES y preferencia guardada.

## API local

| Endpoint | Descripción |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara1980","porta":19800}` |
| `GET /api/demo` | resultado determinista de la demo |
| `POST /api/harvest` | cálculo principal, cuerpo JSON como `exemplo/harvest.json` |

Todos los endpoints son JSON local; nada sale de tu máquina.

## Pruebas

```bash
make check
```

Las pruebas cubren los cálculos del núcleo, la validación, el determinismo del gráfico, la página trilingüe (mismas claves i18n en EN/PT/ES) y los tres README.

## Privacidad

Local-first: escucha solo en 127.0.0.1, cero dependencias, sin CDN, sin telemetría, sin red externa.

## Límites honestos

Cuaderno de campo, no orientación enológica profesional: las ventanas de Brix son rangos típicos, azúcar/alcohol/jugo son estimaciones aproximadas y la madurez también depende de semillas, pieles, sabor y clima. Para decisiones comerciales de vendimia, consulta a un enólogo/agrónomo cualificado y las normas locales.

## Licencia

MIT © 2026 allyxzs
