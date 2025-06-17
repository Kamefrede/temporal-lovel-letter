<script lang="ts">
  import goroutineWorkflow from '../demos/workflows/goroutine.go?raw';
  import indirectionFailWorkflow from '../demos/workflows/indirection_fail.go?raw';
  import AboutMe from "./slides/about-me.svelte";
  import ChecklistSlide from "./slides/checklist-slide.svelte";
  import ImageSlide from "./slides/image-slide.svelte";
  import List from "./slides/list.svelte";
  import SideBySideSlide from "./slides/side-by-side-slide.svelte";
  import SimpleIframe from "./slides/simple-iframe.svelte";
  import Splash from "./slides/splash.svelte";
  import StatementSlide from "./slides/statement-slide.svelte";
  import TitleSlide from "./slides/title-slide.svelte";
  import WorkflowFile from "./slides/workflow-file.svelte";
  import historyJson from '/history.json?url&raw';
  import oakImg from '/oak.png';
  import roundTableImg from '/round-table-alt.png';
  import rustExperienceImg from '/rust-experience.png';
  import setHandler1 from '/set-handler-1.png';
  import setHandler2 from '/set-handler-2.png';
  import temporalCancellationImg from '/temporal-cancellation.png';
  import theyreTheSameImg from '/they-re-the-same-picture.png';
  import thisIsFineGif from "/this-is-fine.gif";
  import tracesImg from '/traces.png';


  // --- Slide 6: ConferenceTalkWorkflow ---
  const conferenceTalkWorkflow = `
@workflow.defn
class ConferenceTalkWorkflow:
    @workflow.run
    async def run(self) -> str:
        await workflow.execute_activity(
            procrastinate,
            schedule_to_close_timeout=timedelta(weeks=4),
        )

        await workflow.execute_activity(panic)

        await workflow.execute_activity(
            prepare_slides,
            retry_policy=RetryPolicy(
                backoff_coefficient=2.0,
                maximum_attempts=10,
            ),
        )

        await workflow.sleep(timedelta(hours=8))

        await workflow.execute_activity(give_talk)

        try:
            await workflow.execute_activity(
                handle_qa,
                retry_policy=RetryPolicy(maximum_attempts=3),
            )
        except ActivityError:
            await workflow.execute_activity(deflect_with_humor)

        return "survived"
`;

  // --- Slide 5: Quick Recap ---
  const quickRecap = {
    title: "What is Temporal.io?",
    list: [
      { item: "Durable execution platform. Workflows survive failures" },
      { item: "Deterministic code constraints. Side-effects wrapped in Activities" },
      { item: 'Think AWS Step Functions, but it\'s just code' },
    ],
  };

  // --- Slide 16: Activity Granularity ---
  const thinActivities = `
@workflow.defn
class PaymentWorkflow:
    @workflow.run
    async def run(self, payment):
        await workflow.execute_activity(
            validate_payment, payment
        )
        await workflow.execute_activity(
            charge_card, payment
        )
        await workflow.execute_activity(
            send_receipt, payment
        )
        await workflow.execute_activity(
            notify_merchant, payment
        )
`;

  const uberActivities = `
@workflow.defn
class PaymentWorkflow:
    @workflow.run
    async def run(self, payment):
        await workflow.execute_activity(
            process_full_payment, payment,
            # validates, charges, sends receipt,
            # notifies merchant. All in one
            start_to_close_timeout=timedelta(
                minutes=5
            ),
        )
`;

  // --- Slide 10: workflow.Go ---

  // --- Slide 12: GZIP codec placeholder ---
  const gzipCodecPlaceholder = `
codec := &codecserver.GZIPCodec{}
client, err := client.Dial(client.Options{
    DataConverter: converter.NewCodecDataConverter(
      converter.GetDefaultDataConverter(),
      converter.NewZlibCodec(converter.ZlibCodecOptions{
        AlwaysEncode: false,
      }),
    ),
})
`;

  // --- Slide 24: Interface indirection ---

  // --- Slide 25: setHandler (uses screenshots) ---

  // --- Slide 18: Features ---
  const temporalFeatures = {
    title: "With Great Power...",
    list: [
      { item: "Worker Versioning. Pin old workers to old workflow versions" },
      { item: "Schedules. Cron jobs on steroids" },
      { item: "Nexus. Cross-namespace workflow communication" },
      { item: "Continue-as-New. Restart workflows with custom initial state" },
      { item: "Timers. Durable sleeps that survive restarts" },
    ],
  };

  // --- Slide 20: Hosting Woes ---
  const hostingList = {
    title: "Hosting Woes",
    list: [
      { item: "Three main ways to run temporal", subitems: ["Temporal Cloud - https://temporal.io/cloud", "Self-hosted with BYO datastore - https://github.com/temporalio/helm-charts", "Temporal CLI - https://github.com/temporalio/cli"]}
    ]
  }

  // --- Slide 22: Tooling ---
  const toolingList = {
    title: "There's a growing ecosystem of tools",
    list: [
      { item: "Workflowcheck. Go linter for non-deterministic workflow code" },
      { item: "ESLint plugin. TypeScript best practices for Temporal" },
      { item: "Temporal skill for Claude Code. AI-assisted workflow development" },
    ],
  };

  // --- Slide 28: Tests can rot ---
  const testsCanRot = {
    title: "...but tests can rot, and your SDK matters",
    list: [
      { item: "Strong recommendation: add a new execution history test for every change in a workflow before every deploy" },
      { item: `Replay tests are only for ensuring backwards compatibility."`}
    ],
  };

  // --- Slide 36: Otel Bonus ---
  const otelWorkaround = `
if strings.HasPrefix(spanName, "RunWorkflow:") {
  parentSpanCtx := trace.SpanContextFromContext(ctx)
  newOpts = append(opts, trace.WithNewRoot())

  if parentSpanCtx.IsValid() {
    newOpts = append(newOpts, trace.WithLinks(
      trace.Link{SpanContext: parentSpanCtx},
    ))
  }
}

_, span := t.Start(ctx, spanName, newOpts...)`

  // --- Slide 37: Survival Guide ---
  const survivalGuideItems = [
    "Use search attributes from day one",
    "Replay test every workflow before deploy",
    "Design activity granularity intentionally (start thin, merge if needed)",
    "Know your infra before adopting a shiny new feature",
    "Do NOT use SQLite outside local dev",
    "Check your OTel span parenting for async workflows",
    "Know your tools' blind spots (and figure out their limitations)",
    "Test your workflows at the seams",
  ];

  // --- Slide 38: Community Resources ---
  const communityResources = {
    title: "You're Not Alone",
    list: [
      { item: "Temporal Community Slack. Active, welcoming, beginner-friendly", subitems: ['https://t.mp/slack'] },
      { item: "Enterprise plan: code reviews with solution architects" },
      { item: "Per-language crash courses on the Temporal website", subitems: ["https://learn.temporal.io/courses/"] },
      { item: "This demo", subitems: ["http://github.com/kamefrede/temporal-love-letter"]}
    ],
  };
</script>

<!-- Slide 1: Title -->
<Splash
  title="Why I Love Temporal.io And Maybe You Should Too"
  subtitle="Tales from an Adoption Story"
  date="Cloud Native Porto — April 2026"
/>

<!-- Slide 2: About Me -->
<AboutMe />

<!-- Slide 3: Disclaimer -->
<TitleSlide title="Disclaimer" />

<!-- Slide 4: Quick Recap -->
<List title={quickRecap.title} list={quickRecap.list} />

<!-- Slide 6: ConferenceTalkWorkflow -->
<WorkflowFile
  language="py"
  title="A Realistic Example of a Workflow"
  fileContent={conferenceTalkWorkflow}
  lineNumbers="|5-8|10|12-17|20|22|24-28|29-30|32"
/>

<!-- Slide 7: A Love Letter (With Footnotes) -->
<TitleSlide title="A Love Letter (With Footnotes)" />

<!-- Slide 8: Bring any language you want! -->
<ImageSlide
  title="Bring any language you want!"
  imageSrc={roundTableImg}
  imageAlt="Knights of the round table meme with language logos"
/>

<!-- Slide 9: But not all SDKs are created equal -->
<ImageSlide
  title="...but not all SDKs are created equal"
  imageSrc={theyreTheSameImg}
  imageAlt="They're the same picture Office meme with Go/JS and Temporal logo"
/>

<!-- Slide 10: Go workflow.Go() example -->
<WorkflowFile
  language="go"
  title="Goroutines in Temporal"
  fileContent={goroutineWorkflow}
  lineNumbers="|11-27|29-35|11-27|"
/>

<!-- Slide 11: Temporal UI history -->
 <SimpleIframe
  title="Where did my goroutine go?"
  src="http://localhost:8080/namespaces/temporal-demo/workflows/demo-goroutine/019d90f2-6e7f-775f-b4f5-d63beba6947f/history"
/>

<!-- Slide 12: GZIP Codec -->
<WorkflowFile
  language="go"
  title="A Tale of a Missing Codec"
  fileContent={gzipCodecPlaceholder}
  lineNumbers=""
/>

<!-- Slide 13: Takeaway -->
<StatementSlide
  statement="Feature parity varies. Before committing to a language, check that the features you need are supported and don't come with any gotchas."
/>

<!-- Slide 14: It's just code -->
<List
  title="It's just code"
  list={[{ item: "Your workflow IS the business logic. Readable, reviewable, testable." }]}
/>

<!-- Slide 15: But code can still be a mess -->
<ImageSlide
  title="...but code can still be a mess"
  imageSrc={thisIsFineGif}
  imageAlt="This is fine gif"
/>

<!-- Slide 16: Activity Granularity -->
<SideBySideSlide
  title="Activity Granularity"
  language="py"
  leftLabel="Thin Activities"
  rightLabel="Uber Activities"
  leftContent={thinActivities}
  rightContent={uberActivities}
/>

<!-- Slide 17: Takeaway -->
<StatementSlide
  statement="Temporal handles the orchestration. The bad decisions? Those are still all yours."
/>

<!-- Slide 18: With Great Power... -->
<List title={temporalFeatures.title} list={temporalFeatures.list} />

<!-- Slide 19: ...if your infra can wield it -->
<ImageSlide
  title="...if your infra can wield it"
  imageSrc={oakImg}
  imageAlt="Pokemon - There's a time and place for everything"
/>

<!-- Slide 20: Takeaway -->
<StatementSlide
  statement="Before adopting a Temporal feature, map your infrastructure constraints first. The feature might be there; your ops team might not be able to support it."
/>

<!-- Slide 20: Hosting Woes -->
<List
  title={hostingList.title}
  list={hostingList.list}
/>

<!-- Slide 22: Growing ecosystem of tools -->
<List title={toolingList.title} list={toolingList.list} />

<!-- Slide 23: ...but trust, then verify -->
<TitleSlide title="...but trust, then verify" />

<!-- Slide 24: Workflowcheck interface indirection -->
<WorkflowFile
  language="go"
  title="I'm sorry I don't quite follow"
  fileContent={indirectionFailWorkflow}
  lineNumbers=""
/>

<!-- Slide 25: ESLint setHandler -->
<ImageSlide
  title="Linter warnings"
  imageSrc={setHandler1}
  imageAlt="ESLint setHandler warning"
/>

<ImageSlide
  title="...can be wrong"
  imageSrc={setHandler2}
  imageAlt="setHandler method signature returns void"
/>

<!-- Slide 26: Takeaway -->
<StatementSlide
  statement="Know what your tools can and can't catch. Trust, but always verify."
/>

<!-- Slide 27: Replay testing is your best friend -->
<WorkflowFile
  language="json"
  title="Replay testing is your best friend"
  fileContent={historyJson}
  lineNumbers=""
/>

<!-- Slide 28: ...but tests can rot -->
<List title={testsCanRot.title} list={testsCanRot.list} />

<!-- Slide 28: The Rust Experience -->
<ImageSlide
  title="The Rust Experience"
  imageSrc={rustExperienceImg}
  imageAlt="Rust SEGFAULT CI log"
/>

<!-- Slide 29: Y U NO CANCEL? -->
<ImageSlide
  title="Y U NO CANCEL?"
  imageSrc={temporalCancellationImg}
  imageAlt="Temporal UI cancellation button"
/>

<!-- Slide 31: Takeaway -->
<StatementSlide
  statement="Replay test religiously. It's your safety net against breaking production workflows."
  subtitle="Test your workflows at the seams. What happens when you cancel, signal, or starve them of expected inputs."
/>

<!-- Slide 32: Temporal UI -->
<SimpleIframe
  title="Best-in-class visibility into your workflows"
  src="http://localhost:8080/namespaces/temporal-demo/workflows"
/>


<!-- Slide 33: Takeaway -->
<StatementSlide
  statement="Use search attributes from day one. Retrofit is painful, and they're a powerful tool to quickly understand and debug what's going on."
/>

<!-- Slide 34: Numbers don't lie -->
<ImageSlide
  title="Numbers don't lie"
  imageSrc={tracesImg}
  imageAlt="p99 latency spike to 1 hour"
/>

<!-- Slide 35: Bonus (OTel workaround) -->
<WorkflowFile
  language="go"
  title="🔨"
  fileContent={otelWorkaround}
  lineNumbers=""
/>

<!-- Slide 36: Survival Guide -->
<ChecklistSlide
  title="Survival Guide"
  items={survivalGuideItems}
/>

<!-- Slide 37: Community Resources -->
<List title={communityResources.title} list={communityResources.list} />

<!-- Slide 38: Thank You -->
<TitleSlide title="Thank you for listening!" />
