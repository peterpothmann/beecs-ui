# Example scenarios

Parameter files for beecs-ui. Values not in a file keep the beecs defaults.

| File | Scenario | Try |
|------|----------|-----|
| `no-pollen.json` | Both flower patches have nectar but no pollen. After the initial 100 g of pollen are used up, the protein of the nurses drops and larvae starve. | `beecs-ui -p examples/no-pollen.json`, then watch the Hive tab. |
| `fewer-eggs.json` | The queen lays at most 1000 instead of 1600 eggs per day. | `beecs-ui -p examples/fewer-eggs.json`, then watch the Colony tab. |
| `seasonal-patches.json` | Four patches at 400 m to 2.5 km whose resources follow the season, shifted by 0 to 90 days, with Berlin weather of 2000 to 2006. | `beecs-ui -p examples/seasonal-patches.json`, then watch the Patches tab. |

Load a file with `-p`, or drop it onto the page.
