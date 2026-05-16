import "./index.css";
import { Composition } from "remotion";
import { GradientDemo } from "./Composition";

export const RemotionRoot: React.FC = () => {
  return (
    <>
      <Composition
        id="GradientDemo"
        component={GradientDemo}
        durationInFrames={1260}
        fps={30}
        width={1920}
        height={1080}
      />
    </>
  );
};
