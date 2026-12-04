import SiteHeader from "@/components/SiteHeader";
import Hero from "@/components/Hero";
import Features from "@/components/Features";
import Translate from "@/components/Translate";
import AskAnything from "@/components/AskAnything";
import HotwordLearning from "@/components/HotwordLearning";
import Privacy from "@/components/Privacy";
import SiteFooter from "@/components/SiteFooter";
import SpeedComparison from "@/components/SpeedComparison";

export default function Home() {
  return (
    <>
      <SiteHeader />
      <main>
        <Hero />
        <SpeedComparison />
        <Privacy />
        <Features />
        <Translate />
        <AskAnything />
        <HotwordLearning />
      </main>
      <SiteFooter />
    </>
  );
}
