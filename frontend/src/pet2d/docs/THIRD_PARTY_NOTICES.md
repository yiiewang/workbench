# Third-party notices for `frontend/src/pet2d`

## Sprite Pet (source-code ideas only)

Parts of this module's behavior state machine, animation timeline logic, sprite loading/validation
ideas and pointer interaction design are adapted from **Sprite Pet**:

- Project: https://github.com/cixiangtao/sprite-pet
- Reviewed commit: `ee6e172498ca822a3157c856e172fd58e0dbfdb1` (v0.5.1)
- License: MIT (source code only)

```
MIT License

Copyright (c) 2026 cixiangtao

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Sprite Pet pet assets (`pets/`) — NOT included and NOT licensed by MIT

The pet manifests and spritesheets under Sprite Pet's `pets/` directory are **not** covered by the
MIT License above. Sprite Pet's `THIRD_PARTY_ASSETS.md` and `pets/NOTICE.md` state that the
project's distribution authorization does not grant downstream reuse rights, and some assets
reference third-party characters or likenesses.

Therefore:

- **No Sprite Pet pet assets are bundled in `frontend/src/pet2d/assets/`, `frontend/src/assets/pet/`,
  `frontend/public/`, or the production `dist/` build.**
- The bundled default character `assets/calico-cat/` is Workbench's own original 2D asset designed
  from the user's reference artwork (source and terms in `frontend/src/assets/pet/CREDITS.md`).
- `CodexAtlasAdapter.ts` and the lab's local loaders only provide **format compatibility**
  (8×9 atlas, 192×208 cells, non-uniform frame durations). They do not include any third-party art.
- A permission request email was sent to the author on 2026-12-16 in an earlier stage, before the
  project owner instructed to use the assets locally without waiting for a reply. No permission
  reply was received; **no further emails are sent or followed up**.
- As a temporary local development decision by the project owner, selected local test pets
  (currently `usagi`, `guga`, `trump`) are placed in the gitignored
  `frontend/.local/sprite-pet-pets/` directory and served **only by the Vite dev server**
  (`vite.config.ts` plugin with `apply: 'serve'`). They are never committed to the Workbench Git
  repository, pushed to GitHub, deployed publicly, packaged into release artifacts, redistributed
  or used commercially. Production builds strip the local loader branch and do not contain these
  assets.
- The default Workbench character is now the custom original 2D asset `calico-cat` (a chibi
  calico kitten designed from the user's own reference artwork; see `ASSET_SPEC.md` and
  `CHARACTER_DESIGN.md`), not any third-party pet pack.
- Third-party assets remain unlicensed for that local use. They must NOT be used as release
  assets; before any public release the local test files must be removed from release
  environments, and the first-party `calico-cat` ownership/licensing record must be confirmed.
