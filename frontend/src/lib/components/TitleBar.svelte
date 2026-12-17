<script lang="ts">
import { Window } from '@wailsio/runtime';

import {
  SquareRegular,
  MinimizeRegular,
  CloseRegular,
} from '@mingcute/svelte/core-regular';
</script>

<div class="w-full h-10 text-fg font-bold flex justify-between" style="--wails-draggable:drag">
  <div class="flex select-none items-center">
  </div>
  <div class="flex text-fg-muted">
    <button class="w-10 flex items-center justify-center hover:bg-raised hover:text-fg" tabindex="-1" onclick={Window.Minimise}>
      <MinimizeRegular size={16} />
    </button>
    <button class="w-10 flex items-center justify-center hover:bg-raised hover:text-fg" tabindex="-1" onclick={Window.ToggleMaximise}>
      <SquareRegular size={16} />
    </button>
    <button class="w-10 flex items-center justify-center hover:bg-raised hover:text-fg" tabindex="-1" onclick={Window.Close}>
      <CloseRegular size={16} />
    </button>
  </div>
</div>
