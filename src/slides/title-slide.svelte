<script lang="ts">
  let { title }: { title: string } = $props();
</script>

<section id="title-slide">
  <div class="relative flex items-center justify-center">
    <div
      class="absolute w-[600px] h-[600px] rounded-full bg-temporalp-300 opacity-20 blur-3xl animate-pulse-glow z-0"
    ></div>
    <h1
      class="font-extrabold text-transparent bg-clip-text
            bg-gradient-to-r from-temporalp-400 via-temporalp-400 to-temporalp-500 drop-shadow-temporalp-800 drop-shadow-sm animate-gradient-slide bg-[length:300%_300%]"
    >
      {title}
    </h1>
  </div>
</section>

<style>
  @keyframes gradient-slide {
    0% {
      background-position: 0% 50%;
    }
    50% {
      background-position: 100% 50%;
    }
    100% {
      background-position: 0% 50%;
    }
  }

  .animate-gradient-slide {
    animation: gradient-slide 15s ease-in-out infinite;
    background-size: 300% 300%;
  }

  @keyframes pulse-glow {
    0%,
    100% {
      transform: scale(1);
      opacity: 0.2;
    }
    50% {
      transform: scale(1.15);
      opacity: 0.35;
    }
  }

  .animate-pulse-glow {
    animation: pulse-glow 3s ease-in-out infinite;
  }
</style>
