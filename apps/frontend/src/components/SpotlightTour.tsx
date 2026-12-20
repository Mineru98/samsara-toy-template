import { useCallback, useEffect, useLayoutEffect, useRef, useState } from 'react';
import { createPortal } from 'react-dom';
import {
  computePopoverPosition,
  type SpotlightPopoverPosition,
  type SpotlightRect,
  type SpotlightSize,
  type SpotlightStep,
} from '../onboarding/spotlight';

interface SpotlightTourProps {
  readonly open: boolean;
  readonly steps: readonly SpotlightStep[];
  readonly onClose: () => void;
}

const CUTOUT_PADDING = 6;
const DEFAULT_POPOVER_SIZE: SpotlightSize = { width: 324, height: 196 };

function getTargetRect(element: HTMLElement): SpotlightRect {
  const rect = element.getBoundingClientRect();
  return {
    top: rect.top - CUTOUT_PADDING,
    left: rect.left - CUTOUT_PADDING,
    width: rect.width + CUTOUT_PADDING * 2,
    height: rect.height + CUTOUT_PADDING * 2,
  };
}

export function SpotlightTour({ open, steps, onClose }: SpotlightTourProps) {
  const [activeSteps, setActiveSteps] = useState<readonly SpotlightStep[]>([]);
  const [stepIndex, setStepIndex] = useState(0);
  const [targetRect, setTargetRect] = useState<SpotlightRect | null>(null);
  const [popoverSize, setPopoverSize] = useState<SpotlightSize>(DEFAULT_POPOVER_SIZE);

  const popoverRef = useRef<HTMLDivElement | null>(null);
  const previousFocusRef = useRef<HTMLElement | null>(null);
  const savedScrollsRef = useRef<Map<HTMLElement, { left: number; top: number }>>(new Map());
  const savedWindowScrollRef = useRef<{ x: number; y: number } | null>(null);

  useEffect(() => {
    if (!open) {
      setActiveSteps([]);
      setTargetRect(null);
      const reducedMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
      const behavior: ScrollBehavior = reducedMotion ? 'auto' : 'smooth';
      for (const [container, pos] of savedScrollsRef.current.entries()) {
        if (container.isConnected) {
          container.scrollTo({ left: pos.left, top: pos.top, behavior });
        }
      }
      savedScrollsRef.current.clear();
      if (savedWindowScrollRef.current) {
        window.scrollTo({
          left: savedWindowScrollRef.current.x,
          top: savedWindowScrollRef.current.y,
          behavior,
        });
        savedWindowScrollRef.current = null;
      }
      if (previousFocusRef.current && previousFocusRef.current.isConnected) {
        previousFocusRef.current.focus({ preventScroll: true });
      }
      previousFocusRef.current = null;
      return;
    }

    previousFocusRef.current =
      document.activeElement instanceof HTMLElement ? document.activeElement : null;
    savedWindowScrollRef.current = { x: window.scrollX, y: window.scrollY };
    savedScrollsRef.current.clear();

    const available = steps.filter((step) => document.querySelector(step.selector) !== null);
    if (available.length === 0) {
      onClose();
      return;
    }

    for (const step of available) {
      let node = document.querySelector<HTMLElement>(step.selector)?.parentElement ?? null;
      while (node && node !== document.body) {
        if (
          !savedScrollsRef.current.has(node) &&
          (node.scrollWidth > node.clientWidth || node.scrollHeight > node.clientHeight)
        ) {
          savedScrollsRef.current.set(node, { left: node.scrollLeft, top: node.scrollTop });
        }
        node = node.parentElement;
      }
    }

    setActiveSteps(available);
    setStepIndex(0);
  }, [open, steps, onClose]);

  const currentStep = activeSteps[stepIndex] ?? null;

  const measureCurrentTarget = useCallback(() => {
    if (!open || !currentStep) {
      return;
    }
    const element = document.querySelector<HTMLElement>(currentStep.selector);
    if (!element) {
      return;
    }
    setTargetRect(getTargetRect(element));
    if (popoverRef.current) {
      const box = popoverRef.current.getBoundingClientRect();
      if (box.width > 0 && box.height > 0) {
        setPopoverSize((prev) =>
          Math.abs(prev.width - box.width) < 1 && Math.abs(prev.height - box.height) < 1
            ? prev
            : { width: box.width, height: box.height },
        );
      }
    }
  }, [open, currentStep]);

  useLayoutEffect(() => {
    if (!open || !currentStep) {
      return;
    }
    const element = document.querySelector<HTMLElement>(currentStep.selector);
    if (!element) {
      if (stepIndex < activeSteps.length - 1) {
        setStepIndex((idx) => idx + 1);
      } else {
        onClose();
      }
      return;
    }

    const reducedMotion = window.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
    element.scrollIntoView({
      behavior: reducedMotion ? 'auto' : 'smooth',
      block: 'nearest',
      inline: 'nearest',
    });

    measureCurrentTarget();

    let rafId = 0;
    const scheduleMeasure = () => {
      cancelAnimationFrame(rafId);
      rafId = requestAnimationFrame(measureCurrentTarget);
    };

    const settleTimer = window.setTimeout(measureCurrentTarget, 280);
    window.addEventListener('resize', scheduleMeasure, { passive: true });
    window.addEventListener('scroll', scheduleMeasure, { capture: true, passive: true });

    const resizeObserver =
      typeof ResizeObserver !== 'undefined' ? new ResizeObserver(scheduleMeasure) : null;
    resizeObserver?.observe(element);

    return () => {
      cancelAnimationFrame(rafId);
      window.clearTimeout(settleTimer);
      window.removeEventListener('resize', scheduleMeasure);
      window.removeEventListener('scroll', scheduleMeasure, { capture: true });
      resizeObserver?.disconnect();
    };
  }, [open, currentStep, stepIndex, activeSteps.length, measureCurrentTarget, onClose]);

  const hasTargetRect = targetRect !== null;

  useLayoutEffect(() => {
    if (!open || !hasTargetRect || !popoverRef.current) {
      return;
    }
    const popoverEl = popoverRef.current;
    const syncSize = () => {
      const box = popoverEl.getBoundingClientRect();
      if (box.width > 0 && box.height > 0) {
        setPopoverSize((prev) =>
          Math.abs(prev.width - box.width) < 1 && Math.abs(prev.height - box.height) < 1
            ? prev
            : { width: box.width, height: box.height },
        );
      }
    };
    syncSize();
    const resizeObserver =
      typeof ResizeObserver !== 'undefined' ? new ResizeObserver(syncSize) : null;
    resizeObserver?.observe(popoverEl);
    return () => resizeObserver?.disconnect();
  }, [open, hasTargetRect, stepIndex]);

  useEffect(() => {
    if (!open || !hasTargetRect) {
      return;
    }
    popoverRef.current?.focus({ preventScroll: true });
  }, [open, stepIndex, hasTargetRect]);

  const isFirst = stepIndex === 0;
  const isLast = stepIndex >= activeSteps.length - 1;

  const handleNext = useCallback(() => {
    if (isLast) {
      onClose();
      return;
    }
    setStepIndex((idx) => Math.min(idx + 1, activeSteps.length - 1));
  }, [isLast, activeSteps.length, onClose]);

  const handlePrev = useCallback(() => {
    setStepIndex((idx) => Math.max(idx - 1, 0));
  }, []);

  useEffect(() => {
    if (!open || activeSteps.length === 0) {
      return;
    }
    function handleKeyDown(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        event.preventDefault();
        onClose();
      } else if (event.key === 'ArrowRight') {
        event.preventDefault();
        handleNext();
      } else if (event.key === 'ArrowLeft') {
        event.preventDefault();
        handlePrev();
      }
    }
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [open, activeSteps.length, onClose, handleNext, handlePrev]);

  if (!open || !currentStep || !targetRect) {
    return null;
  }

  const popoverPos: SpotlightPopoverPosition = computePopoverPosition(
    targetRect,
    popoverSize,
    { width: window.innerWidth, height: window.innerHeight },
    currentStep.placement,
  );

  const arrowStyle =
    popoverPos.placement === 'top' || popoverPos.placement === 'bottom'
      ? { left: `${popoverPos.arrowOffset}px` }
      : { top: `${popoverPos.arrowOffset}px` };

  return createPortal(
    <div className="spotlight-layer" onClick={(e) => e.stopPropagation()}>
      <div className="spotlight-backdrop" aria-hidden="true" />

      <div
        className="spotlight-cutout"
        aria-hidden="true"
        style={{
          top: `${targetRect.top}px`,
          left: `${targetRect.left}px`,
          width: `${targetRect.width}px`,
          height: `${targetRect.height}px`,
        }}
      />

      <div
        ref={popoverRef}
        className={`spotlight-popover spotlight-popover--${popoverPos.placement}`}
        role="dialog"
        aria-modal="true"
        aria-labelledby="spotlight-step-title"
        aria-describedby="spotlight-step-desc"
        tabIndex={-1}
        style={{
          top: `${popoverPos.top}px`,
          left: `${popoverPos.left}px`,
        }}
      >
        <span className="spotlight-popover__arrow" aria-hidden="true" style={arrowStyle} />

        <div className="spotlight-popover__header">
          <span className="spotlight-popover__step">
            {stepIndex + 1} / {activeSteps.length}
          </span>
          <button
            type="button"
            className="btn-icon"
            onClick={onClose}
            aria-label="사용 안내 닫기"
            title="닫기"
          >
            ×
          </button>
        </div>

        <h3 id="spotlight-step-title" className="spotlight-popover__title">
          {currentStep.title}
        </h3>
        <p id="spotlight-step-desc" className="spotlight-popover__desc">
          {currentStep.description}
        </p>

        <div className="spotlight-popover__footer">
          <div className="spotlight-dots" aria-label="안내 단계">
            {activeSteps.map((step, idx) => (
              <button
                key={step.id}
                type="button"
                className={`spotlight-dot ${idx === stepIndex ? 'spotlight-dot--active' : ''}`}
                aria-label={`${idx + 1}단계: ${step.title}`}
                aria-current={idx === stepIndex ? 'step' : undefined}
                onClick={() => setStepIndex(idx)}
              />
            ))}
          </div>

          <div className="spotlight-popover__actions">
            {!isLast ? (
              <button type="button" className="btn btn--text" onClick={onClose}>
                건너뛰기
              </button>
            ) : null}
            {!isFirst ? (
              <button type="button" className="btn btn--ghost btn--sm" onClick={handlePrev}>
                이전
              </button>
            ) : null}
            <button type="button" className="btn btn--primary btn--sm" onClick={handleNext}>
              {isLast ? '시작하기' : '다음'}
            </button>
          </div>
        </div>
      </div>
    </div>,
    document.body,
  );
}
