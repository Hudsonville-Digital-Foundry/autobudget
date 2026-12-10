/** The Autobudget mark: three rising bars. */
export default function Logo({ className = 'size-6' }: { className?: string }) {
    return (
        <svg viewBox="0 0 32 32" aria-hidden="true" className={className}>
            <rect width="32" height="32" rx="7" className="fill-primary" />
            <rect x="7" y="17" width="4" height="8" rx="1" className="fill-primary-foreground" />
            <rect x="14" y="12" width="4" height="13" rx="1" className="fill-primary-foreground" />
            <rect x="21" y="7" width="4" height="18" rx="1" className="fill-primary-foreground" />
        </svg>
    );
}
