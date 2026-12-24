### 0.2.1

Fixes the Astera icon showing as a generic placeholder in the installer.

- **Icon:** Astera in the dmg and zip now shows the star-trail icon correctly, before and after dragging it into Applications.

### 0.2.0

Astera can now update itself.

- **Automatic updates:** From 0.2.0, new versions download silently in the background and are signature-verified; a restart finishes the install, with no need to download from GitHub again. Update packages are installed only when their signature checks out. Version 0.1.x has no update feed, so install 0.2.0 manually once; after that, updates are automatic.
- **Settings wording:** Builds without automatic updates enabled no longer misreport themselves as development builds.

### 0.1.1

Fixes the return-to-home shrink animation occasionally disappearing in fullscreen.

- **Return animation:** In a large or fullscreen window, rebuilding Home on the first return frame could take longer than the animation itself, so the animation was swallowed and Home simply flashed in. The animation clock now starts only after the first frame is presented, each frame advances by a capped amount, and Home is pre-warmed, so the shrink animation plays in full every time.

### 0.1.0

Astera's first public release. A modified version of Incipit (AGPL-3.0), written for whitespace.

Where a star has passed, a page remains.

- **Star-trail icon:** A star's trail draws the letter a, long on the left, short on the right, the star balancing the weight at upper right. Colour deepens toward the star; the bottom loop stays deliberately pale, passing behind the a. Light and dark versions.
- **Onboarding:** On first launch a pen draws the star-trail a in one stroke, the star lighting last. Notebook location, writing style and appearance in four steps, changeable anytime in Settings.
- **Appearance:** Light Catppuccin Latte by default, Nord for dark, or follow the system.
- **Home and desk:** A quiet navigation capsule stands at the left edge and lifts slightly on hover. Home is the shelf; the desk is paper spread open, sheets side by side, editable on hover.
- **Tray:** Dragging a sheet raises the tray. Set a few aside, cross groups, place them one by one; when empty it disappears on its own.
- **Drawn menus:** Context menus wear the theme's colours, icons only for export and trash, delete in red. Native menus remain available in Settings.
- **Writing:** Format marks are structure; a heading's `#` stays on the page. Ellipsis, quote direction and paired symbols are tuned for CJK input. Word counts switch item by item.
- **Distribution:** Universal binary, Developer ID signed and notarized by Apple. Download, unzip, open. Requires macOS 15 or later. Your notebook is a folder you control; backup, sync and moving it are yours to decide.

Astera is modified from Incipit by Yu (Caelyreth) and follows AGPL-3.0. Thanks to the original author.
