<script lang="ts" module>
  import { tv, type VariantProps } from 'tailwind-variants';

  export const buttonVariants = tv({
    base: 'inline-flex items-center justify-center gap-2 whitespace-nowrap rounded-md text-sm font-medium transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2 focus-visible:ring-offset-background disabled:pointer-events-none disabled:opacity-50',
    variants: {
      variant: {
        // Signal orange with ink text and an ink edge, as roockio draws its buttons.
        primary: 'border border-foreground bg-brand text-brand-foreground hover:opacity-90',
        // The page's one call to action (create the account, show the results, pay,
        // apply on a job page): roockio's signature button — orange, ink edge, mono
        // capitals and a hard 6px ink shadow it presses into on hover. One per view.
        cta: 'border border-foreground bg-brand font-mono text-xs uppercase tracking-widest text-brand-foreground shadow-lg transition duration-150 hover:translate-x-0.5 hover:translate-y-0.5 hover:shadow-md active:translate-x-1.5 active:translate-y-1.5 active:shadow-none motion-reduce:transition-none motion-reduce:hover:translate-x-0 motion-reduce:hover:translate-y-0',
        // A bordered white button, lifted a hair off the page: the one look for every
        // non-primary action. It was a grey fill, which beside the outline buttons made two
        // secondary styles that no reader could tell a rule apart from.
        secondary: 'border border-border bg-card text-foreground shadow-xs hover:bg-accent',
        outline: 'border border-border bg-background hover:bg-accent hover:text-accent-foreground',
        ghost: 'hover:bg-accent hover:text-accent-foreground',
        // Filled, for the action that destroys something and cannot be undone —
        // account deletion, not every remove button. A soft `ghost` + destructive
        // text is the right weight for the reversible ones.
        destructive: 'bg-destructive text-destructive-foreground hover:opacity-90',
      },
      size: {
        sm: 'h-8 px-3',
        md: 'h-9 px-4',
        lg: 'h-11 px-6',
        icon: 'size-8',
      },
    },
    defaultVariants: { variant: 'secondary', size: 'md' },
  });

  export type ButtonVariant = VariantProps<typeof buttonVariants>['variant'];
  export type ButtonSize = VariantProps<typeof buttonVariants>['size'];
</script>

<script lang="ts">
  import type { Snippet } from 'svelte';
  import type { HTMLAnchorAttributes, HTMLButtonAttributes } from 'svelte/elements';
  import { cn } from './cn.js';

  type Props = {
    variant?: ButtonVariant;
    size?: ButtonSize;
    class?: string;
    href?: string;
    children: Snippet;
  } & HTMLButtonAttributes &
    HTMLAnchorAttributes;

  let { variant = 'secondary', size = 'md', class: className, href, target, rel, children, ...rest }: Props = $props();

  // A target="_blank" anchor keeps a window.opener handle back to this page unless
  // rel says otherwise — the reverse-tabnabbing gap. Fill in the safe default once,
  // here, rather than relying on every call site to remember it; an explicit `rel`
  // from the caller still wins.
  const effectiveRel = $derived(target === '_blank' ? (rel ?? 'noopener noreferrer') : rel);
</script>

{#if href}
  <!-- eslint-disable-next-line svelte/no-navigation-without-resolve -- generic link primitive; href may be external — e.g. a job's apply URL — so the caller owns resolving internal routes -->
  <a {href} {target} rel={effectiveRel} class={cn(buttonVariants({ variant, size }), className)} {...rest}>
    {@render children()}
  </a>
{:else}
  <button type="button" class={cn(buttonVariants({ variant, size }), className)} {...rest}>
    {@render children()}
  </button>
{/if}
