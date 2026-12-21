cask "netdots" do
  version "0.1.5"
  sha256 "7d5ff1c7d6b2f1b38fcdd2d47a7e83762c0ef524114c6f0631e96961208d66b8"

  url "https://github.com/colinleefish/netdots/releases/download/v#{version}/NetDots-#{version}-macOS.zip"
  name "NetDots"
  desc "Nine-slot network status grid for the menu bar"
  homepage "https://github.com/colinleefish/netdots"

  livecheck do
    url :url
    strategy :github_latest
  end

  depends_on macos: :ventura
  depends_on arch: :arm64

  app "NetDots.app"

  zap trash: [
    "~/Library/Application Support/NetDots",
    "~/Library/Caches/NetDots",
    "~/Library/LaunchAgents/com.colinleefish.netdots.plist",
  ]
end
