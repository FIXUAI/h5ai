# Third-party notices

This repository is a fork of [lrsjng/h5ai](https://github.com/lrsjng/h5ai), with the upstream history retained. The upstream MIT copyright and license are preserved in LICENSE and the Git history.

Legacy source assets under src retain their original notices. The upstream README identified some Material Design icons as CC BY 4.0; see [Google Material Design icons](https://github.com/google/material-design-icons) and [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/).

The rewritten web frontend under web uses its own code-based SVG paths. The production Go build embeds only the new compiled web frontend, not legacy PHP or the old JavaScript bundle. Go modules and npm build dependencies retain their own licenses; versions are locked in go.mod/go.sum and package-lock.json.
