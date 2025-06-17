<script lang="ts">
  let {
    statement,
    subtitle,
  }: {
    statement: string;
    subtitle?: string;
  } = $props();
</script>

<section>
  <div class="flex flex-col items-center justify-center p-16">
    <div class="w-24 h-1 bg-temporalp-500 rounded-full mb-8"></div>
    <p class="text-4xl font-semibold text-neutral-100 leading-relaxed max-w-4xl italic">
      {statement}
    </p>
    {#if subtitle}
      <div class="w-12 h-0.5 bg-temporalp-300 rounded-full my-6"></div>
      <p class="text-2xl text-neutral-300 leading-relaxed max-w-4xl italic">
        {subtitle}
      </p>
    {/if}
    <div class="w-24 h-1 bg-temporalp-500 rounded-full mt-8"></div>
  </div>
</section>
