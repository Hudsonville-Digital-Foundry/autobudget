import { TopNav } from '@/components/top-nav'

export default function AppLayout({ children }: { children: React.ReactNode }) {
  return (
    <div className="min-h-screen flex flex-col bg-background">
      <TopNav />
      <main className="flex-1 container mx-auto py-8 px-4 sm:px-6">
        {children}
      </main>
    </div>
  )
}
