'use client'

import Link from 'next/link'
import { useState } from 'react'
import { Menu, X } from 'lucide-react'
import { Button } from '@/components/ui/button'

const navLinks = [
  { href: '/method', label: 'The Method' },
  { href: '/pricing', label: 'Pricing' },
]

export function MarketingHeader() {
  const [mobileOpen, setMobileOpen] = useState(false)

  return (
    <header className="sticky top-0 z-40 bg-background/80 backdrop-blur-lg">
      <div className="mx-auto flex h-16 max-w-6xl items-center justify-between px-6">
        <Link href="/" className="text-lg font-bold tracking-tight text-primary">
          Autobudget
        </Link>
        <nav className="hidden sm:flex items-center gap-6 text-sm text-muted-foreground">
          {navLinks.map(l => (
            <Link key={l.href} href={l.href} className="hover:text-foreground transition-colors">{l.label}</Link>
          ))}
        </nav>
        <div className="flex items-center gap-3">
          <Button variant="ghost" size="sm" asChild className="hidden sm:inline-flex">
            <Link href="/sign-in">Sign in</Link>
          </Button>
          <Button size="sm" asChild className="hidden sm:inline-flex">
            <Link href="/sign-up">Get started</Link>
          </Button>
          <Button variant="ghost" size="icon" className="sm:hidden" onClick={() => setMobileOpen(!mobileOpen)}>
            {mobileOpen ? <X className="size-5" /> : <Menu className="size-5" />}
          </Button>
        </div>
      </div>
      {mobileOpen && (
        <nav className="sm:hidden bg-card px-6 py-4 space-y-3 text-sm">
          {navLinks.map(l => (
            <Link key={l.href} href={l.href} className="block text-muted-foreground hover:text-foreground" onClick={() => setMobileOpen(false)}>{l.label}</Link>
          ))}
          <div className="flex gap-3 pt-2">
            <Button variant="ghost" size="sm" asChild><Link href="/sign-in">Sign in</Link></Button>
            <Button size="sm" asChild><Link href="/sign-up">Get started</Link></Button>
          </div>
        </nav>
      )}
    </header>
  )
}
