'use client'

import Link from 'next/link'
import { usePathname, useRouter } from 'next/navigation'
import { LayoutDashboard, ListChecks, PiggyBank, Calculator, Settings, LogOut } from 'lucide-react'
import { authClient } from '@/lib/auth-client'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'

const navItems = [
  { href: '/app',          label: 'Dashboard',  icon: LayoutDashboard },
  { href: '/app/bills',    label: 'Bills',       icon: ListChecks },
  { href: '/app/goals',    label: 'Goals',       icon: PiggyBank },
  { href: '/app/escrow',   label: 'Escrow Calc', icon: Calculator },
  { href: '/app/settings', label: 'Settings',    icon: Settings },
]

export function TopNav() {
  const pathname = usePathname()
  const router = useRouter()

  async function handleSignOut() {
    await authClient.signOut()
    router.push('/sign-in')
  }

  return (
    <header className="border-b bg-background/95 backdrop-blur-sm sticky top-0 z-40 shadow-xs">
      <div className="container mx-auto flex h-14 items-center gap-6 px-4">
        <Link href="/app" className="text-base font-bold tracking-tight shrink-0 text-primary">
          Autobudget
        </Link>

        <nav className="flex items-center gap-1 flex-1">
          {navItems.map(item => {
            const isActive = pathname === item.href
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm transition-colors ${
                  isActive
                    ? 'bg-primary/10 font-medium text-primary'
                    : 'text-muted-foreground hover:bg-muted/60 hover:text-foreground'
                }`}
              >
                <item.icon className="size-3.5" />
                {item.label}
              </Link>
            )
          })}
        </nav>

        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="sm" className="shrink-0">
              <LogOut className="size-3.5 mr-1.5" />
              Account
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem onClick={handleSignOut} className="cursor-pointer">
              <LogOut className="size-3.5 mr-2" />
              Sign out
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>
  )
}
