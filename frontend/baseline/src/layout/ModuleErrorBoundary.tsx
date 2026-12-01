import { RotateCcw } from 'lucide-react';
import { Component, type ErrorInfo, type ReactNode } from 'react';
import { Button } from '../ui/Button';

interface ModuleErrorBoundaryProps {
  moduleName: string;
  children: ReactNode;
}

interface ModuleErrorBoundaryState {
  error: Error | null;
}

export class ModuleErrorBoundary extends Component<
  ModuleErrorBoundaryProps,
  ModuleErrorBoundaryState
> {
  state: ModuleErrorBoundaryState = { error: null };

  static getDerivedStateFromError(error: Error): ModuleErrorBoundaryState {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error(`[dreamsite] module "${this.props.moduleName}" crashed`, error, info);
  }

  render() {
    if (this.state.error) {
      return (
        <div className="ds-surface rounded-[var(--ds-radius-lg)] p-6 text-center">
          <p className="text-sm font-medium text-[var(--ds-color-text)]">
            「{this.props.moduleName}」暂时没有响应
          </p>
          <p className="mt-2 text-xs leading-6 text-[var(--ds-color-text-muted)]">
            其他模块不受影响。可以尝试重新加载这个模块。
          </p>
          <Button
            variant="outline"
            size="sm"
            className="mt-4"
            onClick={() => this.setState({ error: null })}
          >
            <RotateCcw className="size-3.5" />
            重试
          </Button>
        </div>
      );
    }

    return this.props.children;
  }
}
