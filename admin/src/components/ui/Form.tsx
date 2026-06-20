type Props = {
  onSubmit: (e: React.FormEvent<HTMLFormElement>) => void;
  className: string;
  children: React.ReactNode;
};
export function Form({ onSubmit, className, children }: Props) {
  return (
    <form onSubmit={onSubmit} className={className}>
      {children}
    </form>
  );
}
