# aquarium-plan

Freshwater aquarium stocking planner: tank volumes, filter and heater sizing,
stocking capacity by adult fish size, schooling minimums and a species
compatibility checker. Standard library only, all rules deterministic.

## Build & Test

```sh
go build ./...
go test ./...
```

## Usage

```sh
aquarium-plan tank 60 30 40            # volumes, filter flow, heater watts
aquarium-plan stock 80 35 45 example/plan.tsv
aquarium-plan check 80 35 45 example/plan.tsv
```

`plan.tsv` lines: `count species-name adultCm temperament minGroup`, `#`
starts a comment. Temperaments: peaceful, semi, aggressive.

## Rules of thumb encoded

- usable volume = full volume minus 10 cm headroom by default
- capacity: every fish needs `2 × adult cm` liters
- schools below their minimum group size are flagged
- filter turnover = 4× tank volume per hour (rounded to 10 L/h)
- heater = 0.5 W per liter, minimum 25 W
- temperament conflicts: aggressive vs peaceful/semi pairs are incompatible;
  size ratio ≥ 3:1 between tank mates raises a "may be eaten" warning

## Packages

- `internal/tank` — volume, usable volume, filter and heater sizing
- `internal/stock` — stocking capacity and school checks
- `internal/compat` — temperament/size compatibility rules

## Example

See `example/plan.tsv`.
