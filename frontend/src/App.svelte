<script>
  // import logo from "./assets/images/logo-universal.png";
  import "carbon-components-svelte/css/white.css";
  import { ContentSwitcher, Switch } from "carbon-components-svelte";
  import { Run } from "../wailsjs/go/main/App.js";
  import SplitPane from "./components/SplitPane.svelte";
  import Head from "./Head.svelte";
  import Request from "./Request.svelte";
  import Response from "./Response.svelte";
  import { currentVariables, replaceVariables } from "./stores/environment.js";
  
  $: variables = $currentVariables;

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

  function run() {
    if (method.length == 0 || url.length == 0) {
      return;
    }
    isLoading = true;
    isError = false;
    btnValue = "Sending";
    result = "";
    let start = new Date().getTime();
    
    const resolvedUrl = replaceVariables(url, variables);
    const resolvedBodyContent = replaceVariables(bodyContent, variables);
    const resolvedHeaders = headers ? headers.map(h => ({
      ...h,
      key: replaceVariables(h.key, variables),
      value: replaceVariables(h.value, variables)
    })) : headers;
    const resolvedParams = params ? params.map(p => ({
      ...p,
      key: replaceVariables(p.key, variables),
      value: replaceVariables(p.value, variables)
    })) : params;
    
    let resolvedArgs = "";
    for (const v of resolvedParams) {
      if (v.key != "") {
        if (resolvedArgs == "") {
          resolvedArgs += "?" + v.key + "=" + v.value;
        } else {
          resolvedArgs += "&" + v.key + "=" + v.value;
        }
      }
    }
    const finalUrl = resolvedUrl.split("?")[0] + resolvedArgs;
    
    Run(method, finalUrl, resolvedBodyContent, contentType, resolvedHeaders)
      .then((res) => {
        let end = new Date().getTime();
        time = end - start + "ms";
        isLoading = false;
        btnValue = "Send";
        responseStatus = res.httpStatus;
        responseContentType = res.contentType;
        responseHeaders = res.headers;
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

  let options = ["Params", "Headers", "Body", "Environment"];
  let selectIndex = 0;
</script>

<main
  style="position: absolute; margin-left: 1%; margin-right:20px;height:98%; min-width:98%"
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
</style>
