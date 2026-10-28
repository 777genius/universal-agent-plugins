import React from 'react';
import {Composition, staticFile, type CalculateMetadataFunction} from 'remotion';
import {FPS, HEIGHT, WIDTH} from './data';
import {DEFAULT_PROPS, ProductFilm, type FilmProps} from './Film';
import {assertManifest, assertSchedule, normalizeManifest, createSchedule, totalFrames} from './timing';

const calculateMetadata: CalculateMetadataFunction<FilmProps> = async ({props}) => {
  let audio = props.audio;
  if (audio.clips.length === 0) {
    const response = await fetch(staticFile('audio/voice-manifest.json'));
    if (response.ok) {
      const value: unknown = await response.json();
      assertManifest(value);
      audio = value;
    } else if (props.requireVoice) {
      throw new Error('Final rendering requires public/audio/voice-manifest.json.');
    }
  }
  assertManifest(audio);
  audio = normalizeManifest(audio);
  const schedule = createSchedule(audio);
  assertSchedule(schedule);
  return {durationInFrames: totalFrames(schedule), props: {...props, audio},
    defaultCodec: 'h264', defaultPixelFormat: 'yuv420p', defaultAudioCodec: 'aac',
    defaultAudioSampleRate: 48000};
};

export function RemotionRoot() {
  return <Composition id="UapProductFilm" component={ProductFilm}
    width={WIDTH} height={HEIGHT} fps={FPS} durationInFrames={totalFrames(createSchedule())}
    defaultProps={DEFAULT_PROPS} calculateMetadata={calculateMetadata}/>;
}
