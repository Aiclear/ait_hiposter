<script>
  import "carbon-components-svelte/css/white.css";
  import { ContentSwitcher, Switch, Tabs, Tab, TabContent } from "carbon-components-svelte";
  import { Run } from "../wailsjs/go/main/App.js";
  import SplitPane from "./components/SplitPane.svelte";
  import Head from "./Head.svelte";
  import Request from "./Request.svelte";
  import Response from "./Response.svelte";
  import FolderManager from "./components/FolderManager.svelte";
  import RequestManager from "./components/RequestManager.svelte";
  import ExecutionSummary from "./components/ExecutionSummary.svelte";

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
  let mainTabIndex = 0;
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
        return (result = res.bodyContent);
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
</script>

<main
  style="position: absolute; margin-left: 1%; margin-right:20px;height:98%; min-width:98%"
>
  <Tabs autoWidth bind:selectedIndex={mainTabIndex}>
    <Tab label="Single Request" />
    <Tab label="Collections" />

    <svelte:fragment slot="content">
      <TabContent style="height: 100%;">
        <div class="single-request-container">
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

          <div class="split-pane-wrapper">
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
          </div>
        </div>
      </TabContent>

      <TabContent style="height: 100%;">
        <div class="collections-layout">
          <div class="left-panel">
            <FolderManager />
          </div>
          <div class="middle-panel">
            <RequestManager />
          </div>
          <div class="right-panel">
            <ExecutionSummary />
          </div>
        </div>
      </TabContent>
    </svelte:fragment>
  </Tabs>
</main>

<style>
  .single-request-container {
    height: 100%;
    display: flex;
    flex-direction: column;
  }

  .split-pane-wrapper {
    flex: 1;
    min-height: 0;
  }

  .collections-layout {
    display: flex;
    height: calc(100vh - 80px);
    margin-top: 16px;
  }

  .left-panel {
    width: 280px;
    height: 100%;
    border-right: 1px solid #e0e0e0;
    overflow: hidden;
  }

  .middle-panel {
    width: 40%;
    height: 100%;
    border-right: 1px solid #e0e0e0;
    overflow: hidden;
  }

  .right-panel {
    flex: 1;
    height: 100%;
    overflow: hidden;
  }
</style>
