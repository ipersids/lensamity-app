// AI-generated: error boundary that shows a fallback when rendering crashes.

import { Component, type ErrorInfo, type ReactNode } from "react";

type ErrorBoundaryProps = {
  children: ReactNode;
  resetKey?: string;
};

type ErrorBoundaryState = {
  error: Error | null;
};

class ErrorBoundary extends Component<ErrorBoundaryProps, ErrorBoundaryState> {
  state: ErrorBoundaryState = { error: null };

  static getDerivedStateFromError(error: Error): ErrorBoundaryState {
    return { error };
  }

  componentDidCatch(error: Error, info: ErrorInfo) {
    console.error(error, info.componentStack);
  }

  componentDidUpdate(prevProps: ErrorBoundaryProps) {
    if (this.state.error && prevProps.resetKey !== this.props.resetKey) {
      this.setState({ error: null });
    }
  }

  render() {
    if (!this.state.error) return this.props.children;

    return (
      <div className="error-fallback" role="alert">
        <h1>Something went wrong.</h1>
        <p>Reload the page to try again.</p>
        <button type="button" onClick={() => window.location.reload()}>
          Reload page
        </button>
        <a href="/">Go to home page</a>
      </div>
    );
  }
}

export default ErrorBoundary;
