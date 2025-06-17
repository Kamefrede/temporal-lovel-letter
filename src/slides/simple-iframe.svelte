<script lang="ts">
  let {
    title,
    src,
  }: {
    title: string;
    src: string;
  } = $props();
</script>

<section>
  <div class="p-8 flex flex-col items-center">
    <h1 class="text-5xl font-bold mb-16">{title}</h1>
    <iframe
      data-src={src}
      title={title}
      style="width: 1400px; height: 750px; zoom: 0.65; border: 1px solid #e5e7eb; border-radius: 8px;"
    ></iframe>
  </div>
</section>
