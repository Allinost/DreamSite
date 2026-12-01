import type { ReactNode } from 'react';
import { Link } from 'react-router-dom';
import { cn } from '../ui/cn';

export interface SmartLinkProps {
  href: string;
  children: ReactNode;
  className?: string;
}

export function SmartLink({ href, children, className }: SmartLinkProps) {
  const external = /^(https?:)?\/\//.test(href) || href.startsWith('mailto:');

  if (external) {
    return (
      <a href={href} className={className} target="_blank" rel="noreferrer">
        {children}
      </a>
    );
  }

  return (
    <Link to={href} className={cn(className)}>
      {children}
    </Link>
  );
}
