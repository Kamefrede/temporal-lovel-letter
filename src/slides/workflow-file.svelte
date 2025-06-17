<script lang="ts">
  type Language = "ts" | "py" | "go" | "json";

  let {
    fileContent,
    lineNumbers,
    title,
    language,
  }: {
    title: string;
    fileContent: string;
    lineNumbers: string;
    language: Language;
  } = $props();
</script>

<section>
  <div class="p-8 flex flex-col items-center">
    <h1 class="text-5xl font-bold mb-16">{title}</h1>

    <pre><code
        data-trim
        data-noescape
        class={`hljs language-${language}`}
        data-line-numbers={lineNumbers}>{fileContent}</code
      ></pre>
  </div>
</section>
