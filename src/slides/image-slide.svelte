<script lang="ts">
  let {
    title,
    imageSrc,
    imageAlt,
  }: {
    title: string;
    imageSrc: string;
    imageAlt?: string;
  } = $props();
</script>

<section>
  <div class="p-8 flex flex-col items-center">
    <h1 class="text-5xl font-bold mb-8">{title}</h1>
    <img
      data-src={imageSrc}
      alt={imageAlt ?? title}
      style="max-height: 500px; max-width: 880px; object-fit: contain; border-radius: 8px;"
    />
  </div>
</section>
