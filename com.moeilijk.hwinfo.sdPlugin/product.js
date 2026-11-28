// The product this plugin is built for, for the Property Inspectors. This is
// the one inspector file that differs between lhm-streamdeck and
// hwinfo-streamdeck by design: the pages take their product texts from here.
// pi_utils.js puts them in place when a page loads, before and without a
// connection to the plugin, because the message below is shown exactly when
// the plugin or its sensor source does not answer.
var PRODUCT = {
  // The sensor source as the user knows it.
  name: "HWiNFO",
  // Heading above the sensor list.
  sensorsHeading: "Sensors",
  // What an inspector shows when the sensor source does not answer, as the
  // html of its message block, per inspector.
  unavailable: {
    reading: "<summary>Unable To Communicate With Sensor Source</summary><p> The plugin is unable to communicate with HWiNFO </p><p>Make sure HWiNFO64 is running in <strong>Sensors-only</strong> mode with <strong>Shared Memory Support</strong> enabled under Settings.</p><p> Full setup details: <a class=\"info\" target=\"_blank\" href=\"https://github.com/moeilijk/hwinfo-streamdeck#hwinfo-stream-deck-plugin\"> documentation </a></p>",
    composite: "<summary>Unable To Communicate With Sensor Source</summary><p>The plugin is unable to communicate with HWiNFO.</p><p>Make sure HWiNFO64 is running in <strong>Sensors-only</strong> mode with <strong>Shared Memory Support</strong> enabled under Settings.</p>",
    derived: "<summary>Unable To Communicate With Sensor Source</summary><p>The plugin is unable to communicate with HWiNFO.</p><p>Make sure HWiNFO64 is running in <strong>Sensors-only</strong> mode with <strong>Shared Memory Support</strong> enabled under Settings.</p>",
    dial: "<summary>Unable To Communicate With Sensor Source</summary><p>Make sure HWiNFO64 is running in Sensors-only mode with Shared Memory Support enabled.</p>",
  },
};
