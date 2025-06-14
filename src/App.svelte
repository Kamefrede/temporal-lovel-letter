<script lang="ts">
  import Reveal from "reveal.js";
  import "reveal.js/dist/theme/black.css";
  import "reveal.js/plugin/highlight/monokai.css";
  import Markdown from "reveal.js/plugin/markdown/markdown.esm.js";
  import { onMount, tick } from "svelte";
  import "./app.css";
  import Presentation from "./Presentation.svelte";

  onMount(async () => {
    await tick();
    const deck = new Reveal({
      plugins: [Markdown],
    });
    deck.initialize();
  });
</script>

<div class="reveal">
  <div class="slides">
    <Presentation />
  </div>
</div>
