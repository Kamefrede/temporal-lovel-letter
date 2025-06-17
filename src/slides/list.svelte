<script lang="ts">
  let {
    list,
    title,
  }: { list: { item: string; subitems?: string[] }[]; title: string } =
    $props();
</script>

<section>
  <div class="p-8 flex flex-col justify-between items-start">
    <h1 class="text-5xl font-bold mb-16">{title}</h1>

    <ul class="space-y-2">
      {#each list as listItem (listItem.item)}
        <li class="text-3xl font-semibold">
          {listItem.item}

          {#if listItem.subitems}
            <ul class="pl-4">
              {#each listItem.subitems as subitem (subitem)}
                <li class="font-normal">{subitem}</li>
              {/each}
            </ul>
          {/if}
        </li>
      {/each}
    </ul>
  </div>
</section>
