<script>
  // import logo from "./assets/images/logo-universal.png";
  import "carbon-components-svelte/css/white.css";
  import { ContentSwitcher, Switch } from "carbon-components-svelte";
  import { Run } from "../wailsjs/go/main/App.js";
  import SplitPane from "./components/SplitPane.svelte";
  import Head from "./Head.svelte";
  import Request from "./Request.svelte";
  import Response from "./Response.svelte";
  import HistorySidebar from "./components/HistorySidebar.svelte";
  import { saveToHistory } from "./utils/historyStore.js";

  let method;
  let url = "";
  let bodyContent;
  let result = "";
  let contentType = "application/none";
  let btnValue = "Send";
  let responseStatus;
  let time;
  let responseContentType;
  let responseHeaders;
  let headers;
  let args = "";
  let params = [{ id: 0, key: "", value: "" }];
  let isLoading = false;
  let isError = false;
  let errMsg = "";
  $: {
    let s = "";
    for (const v of params) {
      if (v.key != "") {
        if (s == "") {
          s += "?" + v.key + "=" + v.value;
        } else {
          s += "&" + v.key + "=" + v.value;
        }
      }
    }
    args = s;
  }
  function updateArgs() {
    url = url.split("?")[0] + args;
  }

  function saveCurrentToHistory() {
    saveToHistory({
      method: method,
      url: url,
      bodyContent: bodyContent,
      contentType: contentType,
      headers: headers ? [...headers] : [],
      params: params ? [...params] : []
    });
  }

  function handleSelectHistory(item) {
    method = item.method || "";
    url = item.url || "";
    bodyContent = item.bodyContent || "";
    contentType = item.contentType || "application/none";
    headers = item.headers ? [...item.headers] : [{ id: 0, key: "", value: "" }];
    params = item.params ? [...item.params] : [{ id: 0, key: "", value: "" }];
  }

  function handleResendHistory(item) {
    method = item.method || "";
    url = item.url || "";
    bodyContent = item.bodyContent || "";
    contentType = item.contentType || "application/none";
    headers = item.headers ? [...item.headers] : [{ id: 0, key: "", value: "" }];
    params = item.params ? [...item.params] : [{ id: 0, key: "", value: "" }];
    run();
  }

  function run() {
    if (method.length == 0 || url.length == 0) {
      return;
    }
    isLoading = true;
    isError = false;
    btnValue = "Sending";
    result = "";
    let start = new Date().getTime();
    Run(method, url, bodyContent, contentType, headers)
      .then((res) => {
        let end = new Date().getTime();
        time = end - start + "ms";
        isLoading = false;
        btnValue = "Send";
        responseStatus = res.httpStatus;
        responseContentType = res.contentType;
        responseHeaders = res.headers;
        saveCurrentToHistory();
        // if (responseContentType.startsWith("application/json")) {
        //   let jsonPretty = JSON.parse(res.bodyContent);

        //   // let jsonPretty = res.bodyContent;

        //   return (result = jsonPretty);
        // } else {
        return (result = res.bodyContent);
        // }
      })
      .catch((e) => {
        isLoading = false;
        isError = true;
        btnValue = "Send";
        console.log(e);
        errMsg = e.toString();
      });
  }

  let options = ["Params", "Headers", "Body"];
  let selectIndex = 0;
  let isSidebarOpen = true;

  function handleSidebarToggle(event) {
    isSidebarOpen = event.detail.isOpen;
  }
</script>

<HistorySidebar 
  bind:isOpen={isSidebarOpen}
  onSelectHistory={handleSelectHistory} 
  onResendHistory={handleResendHistory} 
  on:toggle={handleSidebarToggle}
/>

<main
  class="main-content"
  class:sidebar-open={isSidebarOpen}
>
  <Head on:click={run} bind:theMethod={method} {btnValue} bind:url />
  <ContentSwitcher
    style="min-width:300px; max-width:600px; font-size: 15px;height:35px;"
    size="sm"
    bind:selectedIndex={selectIndex}
  >
    {#each options as op}
      <Switch text={op} />
    {/each}
  </ContentSwitcher>

  <SplitPane pos={50} fixed={false} min={40} max={60} buffer={100}>
    <Request
      slot="a"
      on:click={updateArgs}
      bind:bodyContent
      bind:contentType
      bind:headers
      bind:params
      bind:selectIndex
    />
    <Response
      slot="b"
      bind:result
      {responseStatus}
      {time}
      {responseHeaders}
      {responseContentType}
      {isLoading}
      {isError}
      {errMsg}
    />
  </SplitPane>
</main>

<style>
  .main-content {
    position: absolute;
    left: 20px;
    right: 20px;
    top: 10px;
    bottom: 10px;
    min-width: auto;
    transition: left 0.3s ease;
  }
  
  .main-content.sidebar-open {
    left: 340px;
  }
</style>
