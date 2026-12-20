/* global Ext */
(function () {
  const windowClass = "SYNO.SDS.App.Inlet.Window";

  Ext.define(windowClass, {
    extend: "SYNO.SDS.AppWindow",

    constructor: function (config) {
      const html = window.location.protocol === "https:"
        ? '<iframe src="/inlet/" data-inlet-dsm title="Inlet 文件传输工作台" style="display:block;width:100%;height:100%;border:0"></iframe>'
        : '<p style="padding:16px">请通过 HTTPS 登录 DSM 后打开 Inlet。</p>';

      this.callParent([Ext.apply({
        title: "Inlet",
        layout: "fit",
        resizable: true,
        minimizable: true,
        maximizable: true,
        html,
      }, {
        ...config,
        width: Math.min(1160, Math.max(320, window.innerWidth - 40)),
        height: Math.min(740, Math.max(300, window.innerHeight - 72)),
        stateful: false,
        maximized: false,
      })]);

    },
  });

  Ext.define("SYNO.SDS.App.Inlet.Instance", {
    extend: "SYNO.SDS.AppInstance",
    appWindowName: windowClass,
  });
})();
