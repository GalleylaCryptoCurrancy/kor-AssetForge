# Mobile QR codes

The QR scanner requests the camera permission on iOS and Android. It accepts:

- `assetforge://asset/<id>` and `assetforge:asset:<id>` asset payloads;
- `assetforge://wallet/<address>` wallet payloads; and
- Stellar addresses beginning with `G` or contract addresses beginning with `C`.

Asset payloads open the asset detail route. Wallet payloads open Trade and
prefill the recipient field. Unknown payloads are rejected with an option to
scan again. The QR generator renders a shareable code for arbitrary AssetForge
or wallet values.

Camera and native-module installation must be completed before QR scanning is
available. Physical-device and low-light testing remains required.
