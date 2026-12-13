# CDC adult BMI threshold: bounded case study

This case tests one exact arithmetic translation of CDC's published adult BMI formula and threshold. It is an illustrative two-row sample, not health advice or a diagnosis.

## Sources

- CDC, “Calculating BMI,” published June 18, 2024: <https://www.cdc.gov/growth-chart-training/hcp/using-bmi/calculating-bmi.html>. Metric formula: BMI = weight in kg / height in meters squared; equivalently, BMI = weight in kg / height in cm / height in cm × 10,000.
- CDC, “Adult BMI Categories,” published March 19, 2024: <https://www.cdc.gov/bmi/adult-calculator/bmi-categories.html>. For adults aged 20 and older, the obesity category starts at BMI 30.0; CDC describes BMI as a screening measure to be considered with other health factors, and says its calculator is not a substitute for professional medical advice.

Sources were consulted on December 13, 2026.

## Bounded claim

The manifest asks whether both sample adult weights (81 kg and 82 kg) at 165 cm have BMI below 30. It encodes the published formula without division or rounding:

`weight_kg * 10000 < 30 * height_cm * height_cm`

The strict `<` is intentional: a value exactly at 30 is not “below 30.” The sample weights and height are illustrative inputs, not observed people or CDC examples.

## Expected result

The search space has exactly two assignments and the budget is two, so the run is exhaustive.

- Threshold: `30 * 165 * 165 = 816750`.
- At 81 kg: `81 * 10000 = 810000`, so the assertion is true.
- At 82 kg: `82 * 10000 = 820000`, so the assertion is false.

Expected status: `COUNTEREXAMPLE_FOUND`, with witness `height_cm=165, weight_kg=82`, `evaluated=2`, and `space_size="2"`. `Verify` should reproduce the result for this manifest.

This establishes only that the stated inequality is false for one of these two inputs under the specified formula and threshold. It does not establish a person's health status or make any claim outside this finite domain.

## Reproduce

From the repository root:

```sh
go run ./cmd/origen check cases/cdc-adult-bmi-threshold/manifest.json > /tmp/cdc-bmi-result.json
go run ./cmd/origen verify cases/cdc-adult-bmi-threshold/manifest.json /tmp/cdc-bmi-result.json
```

The adjacent Go test checks the fixed witness, complete evaluation count, and successful verification. `expected-result.json` records the CLI output for this exact manifest.
