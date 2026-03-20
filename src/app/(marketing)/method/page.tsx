import Link from 'next/link'
import { Button } from '@/components/ui/button'
import {
  ArrowRight,
  Shield,
  Wallet,
  TrendingUp,
  Calculator,
  Check,
} from 'lucide-react'

export const metadata = {
  title: 'The Two-Account Method — Autobudget',
  description: 'Learn how splitting your paycheck into two accounts eliminates overdrafts and makes budgeting effortless.',
}

export default function MethodPage() {
  return (
    <>
      {/* ── Hero ── */}
      <section className="bg-background py-24 sm:py-32">
        <div className="max-w-6xl mx-auto px-6 flex flex-col items-center text-center gap-8">
          <p className="text-xs uppercase tracking-widest text-muted-foreground">
            How it works
          </p>

          <h1 className="text-4xl sm:text-6xl font-bold tracking-tighter max-w-3xl">
            The Two-Account Method
          </h1>

          <p className="text-lg text-muted-foreground max-w-xl">
            A ridiculously simple way to never overdraft again. Here&apos;s how
            it works.
          </p>
        </div>
      </section>

      {/* ── Visual Explainer ── */}
      <section className="bg-card py-24">
        <div className="max-w-6xl mx-auto px-6 flex flex-col gap-12">
          <div className="flex flex-col items-center text-center gap-4">
            <h2 className="text-3xl sm:text-4xl font-bold tracking-tight">
              One paycheck. Two accounts. Zero stress.
            </h2>
            <p className="text-lg text-muted-foreground max-w-xl">
              Every time you get paid, your money splits automatically — the
              right amount goes to bills, the rest is yours to spend.
            </p>
          </div>

          {/* Flow diagram */}
          <div className="flex flex-col items-center gap-6">
            {/* Paycheck */}
            <div className="bg-background border border-border rounded-sm px-8 py-6 flex flex-col items-center gap-2 w-full max-w-xs">
              <p className="text-xs uppercase tracking-widest text-muted-foreground">
                Your paycheck
              </p>
              <p className="text-4xl font-bold tracking-tighter text-primary">
                $3,200
              </p>
              <p className="text-xs text-muted-foreground">hits your bank</p>
            </div>

            {/* Arrow down */}
            <div className="flex flex-col items-center gap-1 text-muted-foreground">
              <div className="w-px h-6 bg-border" />
              <p className="text-xs uppercase tracking-widest">splits into</p>
              <div className="w-px h-6 bg-border" />
            </div>

            {/* Two account cards */}
            <div className="grid sm:grid-cols-2 gap-6 w-full max-w-2xl">
              {/* Bills Account */}
              <div className="bg-background border border-border rounded-sm p-8 flex flex-col gap-4">
                <div className="flex items-center gap-3">
                  <Shield className="size-5 text-primary shrink-0" />
                  <p className="font-bold text-lg">Bills Account</p>
                </div>
                <p className="text-muted-foreground">
                  This is your &quot;set it and forget it&quot; account. Rent,
                  utilities, subscriptions — every fixed expense is paid from
                  here. You never touch this money.
                </p>
                <p className="text-2xl font-bold tracking-tight text-primary">
                  $2,100
                </p>
                <p className="text-xs uppercase tracking-widest text-muted-foreground">
                  Goes here automatically
                </p>
              </div>

              {/* Spending Account */}
              <div className="bg-background border border-border rounded-sm p-8 flex flex-col gap-4">
                <div className="flex items-center gap-3">
                  <Wallet className="size-5 text-primary shrink-0" />
                  <p className="font-bold text-lg">Spending Account</p>
                </div>
                <p className="text-muted-foreground">
                  Whatever lands here is yours — guilt-free. Groceries, eating
                  out, fun, whatever. If it&apos;s in this account, you can
                  spend it without a second thought.
                </p>
                <p className="text-2xl font-bold tracking-tight text-primary">
                  $1,100
                </p>
                <p className="text-xs uppercase tracking-widest text-muted-foreground">
                  Yours to spend freely
                </p>
              </div>
            </div>
          </div>
        </div>
      </section>

      {/* ── Benefits ── */}
      <section className="bg-background py-24">
        <div className="max-w-6xl mx-auto px-6 flex flex-col gap-12">
          <div className="flex flex-col items-center text-center gap-4">
            <p className="text-xs uppercase tracking-widest text-muted-foreground">
              The benefits
            </p>
            <h2 className="text-3xl sm:text-5xl font-bold tracking-tight">
              Why it works
            </h2>
            <p className="text-lg text-muted-foreground max-w-xl">
              No spreadsheets. No willpower. No anxiety. Just a simple system
              that runs in the background.
            </p>
          </div>

          <div className="grid sm:grid-cols-2 gap-6">
            {/* Benefit 1 */}
            <div className="bg-card rounded-sm p-8 flex flex-col gap-4">
              <Shield className="size-6 text-primary" />
              <p className="font-bold text-lg">Never overdraft on bills</p>
              <p className="text-muted-foreground">
                Because your bills money is always set aside the moment your
                paycheck arrives, there&apos;s nothing to accidentally spend.
                Your rent is safe before you even wake up.
              </p>
            </div>

            {/* Benefit 2 */}
            <div className="bg-card rounded-sm p-8 flex flex-col gap-4">
              <Wallet className="size-6 text-primary" />
              <p className="font-bold text-lg">Spend guilt-free</p>
              <p className="text-muted-foreground">
                When you know your bills are covered, spending what&apos;s left
                feels great — because it actually is fine. No more doing math in
                your head at the grocery store.
              </p>
            </div>

            {/* Benefit 3 */}
            <div className="bg-card rounded-sm p-8 flex flex-col gap-4">
              <TrendingUp className="size-6 text-primary" />
              <p className="font-bold text-lg">Save automatically</p>
              <p className="text-muted-foreground">
                Savings goals get folded right into your split. The money moves
                before you see it, so you never have to rely on willpower to
                &quot;save what&apos;s left.&quot; There&apos;s never anything
                left — it&apos;s already saved.
              </p>
            </div>

            {/* Benefit 4 */}
            <div className="bg-card rounded-sm p-8 flex flex-col gap-4">
              <Calculator className="size-6 text-primary" />
              <p className="font-bold text-lg">
                Works with any income or pay schedule
              </p>
              <p className="text-muted-foreground">
                Paid weekly, biweekly, monthly, or irregularly? It doesn&apos;t
                matter. The method adapts to when and how much you get paid —
                not the other way around.
              </p>
            </div>
          </div>
        </div>
      </section>

      {/* ── How Autobudget Helps ── */}
      <section className="bg-card py-24">
        <div className="max-w-6xl mx-auto px-6 flex flex-col items-center text-center gap-12">
          <div className="flex flex-col items-center gap-4 max-w-2xl">
            <p className="text-xs uppercase tracking-widest text-muted-foreground">
              Where the app comes in
            </p>
            <h2 className="text-3xl sm:text-5xl font-bold tracking-tight">
              How Autobudget helps
            </h2>
            <p className="text-lg text-muted-foreground">
              The two-account method is free to do on your own — we just handle
              all the math so you don&apos;t have to think about it.
            </p>
          </div>

          <ul className="flex flex-col gap-5 text-left w-full max-w-lg">
            {[
              'Calculates your exact split — down to the dollar — based on your bills and pay schedule',
              'Tracks every bill so nothing gets forgotten, even annual ones that only hit once a year',
              'Projects your Bills account balance 12 months ahead so you can spot gaps before they happen',
            ].map((item) => (
              <li key={item} className="flex items-start gap-4 text-lg text-muted-foreground">
                <Check className="size-5 text-primary shrink-0 mt-1" />
                {item}
              </li>
            ))}
          </ul>

          <Button size="lg" asChild>
            <Link href="/sign-up">
              Try it free <ArrowRight className="size-4 ml-2" />
            </Link>
          </Button>
        </div>
      </section>

      {/* ── Final CTA ── */}
      <section className="bg-background py-24 sm:py-32">
        <div className="max-w-6xl mx-auto px-6 flex flex-col items-center text-center gap-8">
          <h2 className="text-3xl sm:text-5xl font-bold tracking-tight max-w-xl">
            Ready to set it up?
          </h2>

          <p className="text-lg text-muted-foreground max-w-md">
            Set up in 5 minutes. No bank connection needed.
          </p>

          <Button size="lg" asChild>
            <Link href="/sign-up">
              Try it free <ArrowRight className="size-4 ml-2" />
            </Link>
          </Button>
        </div>
      </section>
    </>
  )
}
