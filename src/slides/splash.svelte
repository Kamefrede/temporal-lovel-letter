<script lang="ts">
  let {
    title,
    subtitle,
    date,
  }: {
    title: string;
    subtitle: string;
    date: string;
  } = $props();
</script>

<section>
  <div class="flex flex-row items-center justify-center">
    <img
      src="./temporal-logomark.svg"
      alt="temporal logo"
      class="w-32 h-32 m-4"
    />
    <h1 class="text-temporalp-500">{title}</h1>
  </div>

  <h6 class="mb-0">{subtitle}</h6>
  {#if date}
    <p class="text-temporals-500 mt-0">{date}</p>
  {/if}
</section>
