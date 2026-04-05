export default function Footer() {
  return (
    <footer className="border-t border-slate-200 dark:border-slate-800 mt-auto">
      <div className="container mx-auto px-4 max-w-5xl py-6 flex flex-col sm:flex-row items-center justify-between gap-3 text-xs text-slate-400 dark:text-slate-500">
        <span>&copy; {new Date().getFullYear()} SnipShare &mdash; Share code snippets with the world.</span>
        <div className="flex items-center gap-4">
          <a href="#" className="hover:text-blue-600 dark:hover:text-blue-400 transition-colors">Privacy</a>
          <a href="#" className="hover:text-blue-600 dark:hover:text-blue-400 transition-colors">Terms</a>
          <a href="#" className="hover:text-blue-600 dark:hover:text-blue-400 transition-colors">API</a>
        </div>
      </div>
    </footer>
  );
}
