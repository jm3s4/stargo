import { Layout as BasicLayout } from '@rspress/core/theme-original';

const Layout = () => (
  <BasicLayout
    afterNavMenu={
      <div className="stargo-nav-actions">    
        <a
          href="/stargo/getting-started/installation"
          className="stargo-button stargo-button--primary"
        >
          Install
        </a>
      </div>
    }
  />
);

export * from '@rspress/core/theme-original';
export { Layout };
