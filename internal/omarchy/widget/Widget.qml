import QtQuick
import Quickshell
import qs.Commons
import qs.Ui

// openwises-gateway's icon in Omarchy's bar, put there by openwises-gateway (Settings → Bar icon).
// A click drops down its panel under the bar, where the click was; a right
// click opens its window. openwises-gateway is started if it isn't running.
BarWidget {
  id: root
  moduleName: "openwises.gateway"

  // written in by openwises-gateway when it puts the widget here
  readonly property string openwises-gateway: "__OPENWISES_GATEWAY__"

  implicitWidth: button.implicitWidth
  implicitHeight: button.implicitHeight

  BarIconButton {
    id: button
    anchors.fill: parent
    bar: root.bar
    text: String.fromCodePoint(0xf15c6) // nf-md-bird
    tooltipText: "openwises-gateway"
    onPressed: function(b) {
      Quickshell.execDetached(b === Qt.RightButton ? [root.openwises-gateway, "app"] : [root.openwises-gateway, "panel"])
    }
  }
}
