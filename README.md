# Wyoming Go

A work-in-progress implementation of the [Wyoming Protocol](https://github.com/rhasspy/wyoming) in Go.

## What is Wyoming?

Wyoming is a peer-to-peer communication protocol for voice assistants, using a simple JSON-based messaging format with PCM audio streaming. It enables services like speech recognition, text-to-speech, wake word detection, intent recognition, and voice activity detection to communicate effectively.

## Examples

This repository includes three example implementations:

1. **Local Satellite** (`examples/local-satellite/`) - A complete satellite implementation that includes wake word detection, microphone streaming, audio playback and timer functionality.

2. **Remote Microphone** (`examples/remote-mic/`) - A simple microphone server that streams audio using the Wyoming protocol.

3. **Remote Wake Word** (`examples/remote-wakeword/`) - A wake word detection service that accepts audio and detects wake words.

## Development Status

This is a work-in-progress implementation. The API and features may change as development continues.

## More Information

For detailed information about the Wyoming protocol specification, please refer to the [official Wyoming protocol repository](https://github.com/rhasspy/wyoming).