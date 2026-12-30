using System;
using System.Collections.Generic;
using System.Globalization;
using System.IO;
using System.Net;
using System.Net.Sockets;
using System.Reflection;
using System.Security.Principal;
using System.Text;
using System.Threading;
using LibreHardwareMonitor.Hardware;

internal static class Program {
    static readonly CultureInfo Invariant = CultureInfo.InvariantCulture;
    static string Driver() {
        try {
            var t = typeof(Computer).Assembly.GetType("LibreHardwareMonitor.PawnIo.PawnIo");
            var prop = t?.GetProperty("IsInstalled", BindingFlags.Public|BindingFlags.NonPublic|BindingFlags.Static);
            if (prop != null) return (bool)prop.GetValue(null) ? "installed" : "missing";
        } catch {}
        return "unknown";
    }

    static void Sample(IHardware hw, List<string> output) {
        hw.Update();
        foreach (var s in hw.Sensors) {
            float? value = s.Value;
            if (!value.HasValue || float.IsInfinity(value.Value) || float.IsNaN(value.Value)) continue;
            string key = null;
            if (hw.HardwareType == HardwareType.Cpu) {
                if (s.SensorType == SensorType.Temperature) {
                    if (s.Name == "CPU Package" || s.Name == "Core (Tctl/Tdie)" || s.Name == "CPU (Tctl/Tdie)") key = "cpuTemp";
                    else if ((s.Name.StartsWith("CPU Core #", StringComparison.Ordinal) || s.Name.StartsWith("P-Core #", StringComparison.Ordinal) || s.Name.StartsWith("E-Core #",StringComparison.Ordinal)||s.Name.StartsWith("Core #", StringComparison.Ordinal)) && !s.Name.Contains("Distance")) key = "core"+s.Index;
                }
                if (s.SensorType == SensorType.Power && (s.Name=="CPU Package" || s.Name=="Package")) key="cpuW";
            } else if (hw.HardwareType == HardwareType.GpuNvidia) {
                if (s.SensorType == SensorType.Voltage && s.Name.IndexOf("Core",StringComparison.OrdinalIgnoreCase)>=0) key="volts";
                if (s.SensorType == SensorType.Fan && s.Index==0) key="rpm";
            }
            if (key!=null) output.Add(key+"="+value.Value.ToString("R",Invariant));
        }
    }
    // Output only. Never accept paths, hardware commands or network addresses.
    static int Main(string[] args) {
        int port;
        if (args.Length!=2 || !int.TryParse(args[0],out port) || port<1024 ||
            port>65535 || !System.Text.RegularExpressions.Regex.IsMatch(args[1],@"\A[A-Za-z0-9_-]{32}\z")) return 2;
        try {
            using(var socket=new TcpClient()) {
                socket.Connect(IPAddress.Loopback,port);
                socket.SendTimeout=3000;
                using(var writer=new StreamWriter(socket.GetStream(),new UTF8Encoding(false)) {AutoFlush=true}) {
                    writer.WriteLine(args[1]);
                    var elevated=new WindowsPrincipal(WindowsIdentity.GetCurrent()).IsInRole(WindowsBuiltInRole.Administrator);
                    var pc=new Computer {IsCpuEnabled=true, IsGpuEnabled=true};
                    try {
                        pc.Open();
                        string status=Driver()+" "+(elevated?"admin":"user");
                        while(!socket.Client.Poll(0,SelectMode.SelectRead)) {
                            bool cpu=false, gpu=false;
                            var values=new List<string>{status};
                            foreach(var hw in pc.Hardware) {
                                if(hw.HardwareType==HardwareType.Cpu && !cpu) cpu=true;
                                else if(hw.HardwareType==HardwareType.GpuNvidia && !gpu) gpu=true;
                                else continue;
                                try { Sample(hw,values); } catch { values.Add("partial"); }
                            }
                            writer.WriteLine(string.Join(" ",values));
                            Thread.Sleep(1000);
                        }
                    } finally { pc.Close(); }
                }
            }
            return 0;
        } catch { return 1; }
    }
}
